package engine

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"

	"github.com/evcorehq/octaneadapters/control"
)

// The names of members that several rules use.
const (
	connectorID     = "connectorId"
	evseID          = "evseId"
	chargingProfile = "chargingProfile"
	firmware        = "firmware"
	purpose         = "chargingProfilePurpose"
	requestID       = "requestId"
	stackLevel      = "stackLevel"
	transactionID   = "transactionId"
	certificateType = "certificateType"
	idTag           = "idTag"
	idToken         = "idToken"
	idMember        = "id"
	typeMember      = "type"
)

// noMembers is the length of an empty object.
const noMembers = 0

const (
	// onlyID is an id that OCPP 2.1 requires and OCPP 1.6 does not have. The
	// station does not get it.
	onlyID = 1
	// onlyConnector is the connector of an EVSE. A connector of OCPP 1.6 is an
	// EVSE with one connector (OCPP 2.1 Part 1, section 7).
	onlyConnector = 1
	// wholeStation is the connectorId of the Charge Point itself (OCPP 1.6
	// section 3.8).
	wholeStation = json.Number("0")
)

// object is a JSON object.
type object map[string]any

// rule changes a request of OCPP 1.6 to the form of OCPP 2.1.
type rule struct {
	// change moves the members of the request.
	change func(from object) object
	// action is the name of the message in OCPP 2.1. Empty means the same.
	action string
	// marks are members that only the request of OCPP 1.6 has. A request
	// without one is of OCPP 2.x. No marks means that OCPP 2.x does not have
	// the action.
	marks []string
}

// rules16 returns a rule for each request that OCPP 1.6 writes in another way
// than OCPP 2.1.
func rules16() map[string]rule {
	return map[string]rule{
		"RemoteStartTransaction": {
			action: actionStart, change: remoteStart, marks: nil,
		},
		"RemoteStopTransaction": {
			action: "RequestStopTransaction", change: remoteStop, marks: nil,
		},
		"ExtendedTriggerMessage": {
			action: "TriggerMessage", change: triggerMessage, marks: nil,
		},
		"SignedUpdateFirmware": {
			action: "UpdateFirmware",
			change: func(from object) object { return from },
			marks:  nil,
		},
		"ChangeAvailability": {
			action: "", change: changeAvailability, marks: []string{typeMember},
		},
		"ClearChargingProfile": {
			action: "", change: clearChargingProfile,
			marks: []string{idMember, connectorID, purpose, stackLevel},
		},
		"GetCompositeSchedule": {
			action: "", change: getCompositeSchedule,
			marks: []string{connectorID},
		},
		"GetInstalledCertificateIds": {
			action: "", change: getInstalledCertificates,
			marks: []string{certificateType},
		},
		"InstallCertificate": {
			action: "", change: installCertificate,
			marks: []string{certificateType},
		},
		"ReserveNow": {
			action: "", change: reserveNow, marks: []string{idTag},
		},
		"SendLocalList": {
			action: "", change: sendLocalList, marks: []string{"listVersion"},
		},
		"SetChargingProfile": {
			action: "", change: setChargingProfile,
			marks: []string{"csChargingProfiles"},
		},
		"TriggerMessage": {
			action: "", change: triggerMessage, marks: []string{connectorID},
		},
		"UnlockConnector": {
			action: "", change: unlockConnector, marks: []string{connectorID},
		},
		"UpdateFirmware": {
			action: "", change: updateFirmware, marks: []string{"location"},
		},
	}
}

// shared returns the command that tcsms gets for a step of Octane. Octane
// writes the request in the OCPP version of the station. tcsms takes the form
// of OCPP 2.1 for a station of every version, and the engine puts it back in
// the words of the version of the station. A payload that is no JSON object
// goes on as it is, and tcsms refuses it.
func shared(
	action string,
	payload json.RawMessage,
) (string, json.RawMessage, error) {
	change, known := rules16()[action]
	if !known {
		return action, payload, nil
	}

	request, isObject := decode(payload)
	if !isObject || !change.fits(request) {
		return action, payload, nil
	}

	if action == "ExtendedTriggerMessage" && !isExtended(request) {
		return "", nil, fmt.Errorf(
			"%w: the engine sends TriggerMessage for %v",
			control.ErrNotSupported, request[requestedMessage],
		)
	}

	if change.action != "" {
		action = change.action
	}

	body, err := json.Marshal(change.change(request))
	if err != nil {
		return "", nil, fmt.Errorf("encode %s: %w", action, err)
	}

	return action, body, nil
}

// decode returns the JSON object in payload, with its numbers as they are
// written.
func decode(payload json.RawMessage) (object, bool) {
	// The decoder reads only the first value and ignores what follows it.
	if !json.Valid(payload) {
		return nil, false
	}

	var request object

	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.UseNumber()

	err := decoder.Decode(&request)

	return request, err == nil && request != nil
}

// fits tells that the request is of OCPP 1.6.
func (r rule) fits(request object) bool {
	for _, mark := range r.marks {
		if _, given := request[mark]; given {
			return true
		}
	}

	return len(r.marks) == noMarks
}

// noMarks is the number of marks of an action that only OCPP 1.6 has.
const noMarks = 0

// move sets the member newName of target to the member oldName, if given.
func (o object) move(target object, oldName, newName string) {
	if value, given := o[oldName]; given {
		target[newName] = value
	}
}

// keep copies the members with the names to target.
func (o object) keep(target object, names ...string) {
	for _, name := range names {
		o.move(target, name, name)
	}
}

// member returns the object with the name, or an empty one.
func (o object) member(name string) object {
	inner, _ := o[name].(map[string]any) //nolint:revive // nil is empty

	return inner
}

// token moves an idTag to an IdTokenType. An idTag has no type: it is the
// identifier of an RFID card in most stations.
func (o object) token(target object, oldName, newName string) {
	if value, given := o[oldName]; given {
		target[newName] = object{idToken: value, typeMember: "ISO14443"}
	}
}

// evse moves the connectorId to an EVSEType. OCPP 2.1 leaves it out for the
// whole station.
func (o object) evse(target object) {
	if value, given := o[connectorID]; given && value != wholeStation {
		target["evse"] = object{idMember: value}
	}
}

// remoteStart: RemoteStartTransaction.req (section 6.33).
func remoteStart(from object) object {
	target := object{"remoteStartId": onlyID}

	from.token(target, idTag, idToken)
	from.move(target, connectorID, evseID)
	from.profile(target, chargingProfile)

	return target
}

// remoteStop: RemoteStopTransaction.req (section 6.35).
func remoteStop(from object) object {
	target := object{}

	from.text(target, transactionID)

	return target
}

// text copies a number as a text: a transactionId is a text in OCPP 2.x.
func (o object) text(target object, name string) {
	if value, given := o[name]; given {
		target[name] = fmt.Sprint(value)
	}
}

// changeAvailability: ChangeAvailability.req (section 6.7).
func changeAvailability(from object) object {
	target := object{}

	from.move(target, typeMember, "operationalStatus")
	from.evse(target)

	return target
}

// clearChargingProfile: ClearChargingProfile.req (section 6.13).
func clearChargingProfile(from object) object {
	target, criteria := object{}, object{}

	from.move(target, idMember, "chargingProfileId")
	from.move(criteria, connectorID, evseID)
	from.keep(criteria, stackLevel)
	from.purpose(criteria)

	if len(criteria) > noMembers {
		target["chargingProfileCriteria"] = criteria
	}

	return target
}

// getCompositeSchedule: GetCompositeSchedule.req (section 6.21).
func getCompositeSchedule(from object) object {
	target := object{}

	from.move(target, connectorID, evseID)
	from.keep(target, "duration", "chargingRateUnit")

	return target
}

// certificateUse returns the value of OCPP 2.1 for a certificateType of the
// Security Whitepaper (section 6.4).
func certificateUse(value any) any {
	if value == "CentralSystemRootCertificate" {
		return "CSMSRootCertificate"
	}

	return value
}

// getInstalledCertificates: GetInstalledCertificateIds.req (Security
// Whitepaper, section 5.7) has one type. OCPP 2.x has a list.
func getInstalledCertificates(from object) object {
	kind := from[certificateType]
	if _, isList := kind.([]any); isList {
		return from
	}

	return object{certificateType: []any{certificateUse(kind)}}
}

// installCertificate: InstallCertificate.req (Security Whitepaper, section
// 5.11).
func installCertificate(from object) object {
	from[certificateType] = certificateUse(from[certificateType])

	return from
}

// reserveNow: ReserveNow.req (section 6.37). connectorId 0 is no specific
// connector, which OCPP 2.1 says with no evseId.
func reserveNow(from object) object {
	target := object{}

	from.move(target, "reservationId", idMember)
	from.move(target, "expiryDate", "expiryDateTime")
	from.token(target, idTag, idToken)
	from.token(target, "parentIdTag", "groupIdToken")

	if from[connectorID] != wholeStation {
		from.move(target, connectorID, evseID)
	}

	return target
}

// sendLocalList: SendLocalList.req (section 6.41).
func sendLocalList(from object) object {
	const list = "localAuthorizationList"

	target := object{}

	from.move(target, "listVersion", "versionNumber")
	from.keep(target, "updateType")

	items, isList := from[list].([]any)
	if !isList {
		return target
	}

	entries := make([]object, len(items))
	for index := range items {
		entries[index] = authorization(items[index])
	}

	target[list] = entries

	return target
}

// authorization moves an AuthorizationData (section 7.1).
func authorization(item any) object {
	const info = "idTagInfo"

	entry, _ := item.(map[string]any) //nolint:revive // nil is empty
	target := object{}

	object(entry).token(target, idTag, idToken)

	if _, given := entry[info]; given {
		moved, from := object{}, object(entry).member(info)

		from.keep(moved, "status")
		from.move(moved, "expiryDate", "cacheExpiryDateTime")
		from.token(moved, "parentIdTag", "groupIdToken")

		target["idTokenInfo"] = moved
	}

	return target
}

// setChargingProfile: SetChargingProfile.req (section 6.43).
func setChargingProfile(from object) object {
	target := object{}

	from.move(target, connectorID, evseID)
	from.profile(target, "csChargingProfiles")

	return target
}

// profile moves the ChargingProfile (section 7.8) with the name.
func (o object) profile(target object, name string) {
	if _, given := o[name]; !given {
		return
	}

	profile, moved := o.member(name), object{}

	profile.move(moved, "chargingProfileId", idMember)
	profile.text(moved, transactionID)
	profile.purpose(moved)
	profile.keep(moved, "chargingProfileKind", stackLevel, "recurrencyKind",
		"validFrom", "validTo")

	// OCPP 2.1 has a list of schedules, each with an id.
	schedule := object{}
	maps.Copy(schedule, profile.member("chargingSchedule"))

	schedule[idMember] = onlyID
	moved["chargingSchedule"] = []any{schedule}

	target[chargingProfile] = moved
}

// purpose moves a ChargingProfilePurposeType (section 7.10).
func (o object) purpose(target object) {
	o.keep(target, purpose)

	if target[purpose] == "ChargePointMaxProfile" {
		target[purpose] = "ChargingStationMaxProfile"
	}
}

const (
	// requestedMessage is the member of TriggerMessage.req with the message.
	requestedMessage = "requestedMessage"
	// signCertificate is the MessageTriggerEnumType that asks for a new
	// certificate of the Charge Point (Security Whitepaper, section 6.16).
	signCertificate = "SignChargePointCertificate"
)

// isExtended tells that only ExtendedTriggerMessage can ask for the message.
func isExtended(request object) bool {
	message := request[requestedMessage]

	return message == signCertificate || message == "LogStatusNotification"
}

// triggerMessage: TriggerMessage.req (section 6.51) and
// ExtendedTriggerMessage.req (Security Whitepaper, section 5.5).
func triggerMessage(from object) object {
	target := object{}

	from.keep(target, requestedMessage)
	from.evse(target)

	if target[requestedMessage] == signCertificate {
		target[requestedMessage] = "SignChargingStationCertificate"
	}

	return target
}

// unlockConnector: UnlockConnector.req (section 6.53).
func unlockConnector(from object) object {
	if _, given := from[evseID]; given {
		return from
	}

	return object{evseID: from[connectorID], connectorID: onlyConnector}
}

// updateFirmware: UpdateFirmware.req (section 6.55).
func updateFirmware(from object) object {
	image := object{}

	from.keep(image, "location")
	from.move(image, "retrieveDate", "retrieveDateTime")

	target := object{requestID: onlyID, firmware: image}

	from.keep(target, "retries", "retryInterval")

	return target
}

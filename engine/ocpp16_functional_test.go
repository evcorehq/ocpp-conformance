//go:build !unit && !integration

package engine_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/evcorehq/octaneadapters/control"
)

const (
	pathCommands = "/stations/CP01/commands/"
	card         = `{"idToken":"CARD-1","type":"ISO14443"}`
	noFields     = `{}`

	actionStart    = "RequestStartTransaction"
	actionTrigger  = "TriggerMessage"
	actionUpdate   = "UpdateFirmware"
	actionProfile  = "SetChargingProfile"
	actionClear    = "ClearChargingProfile"
	actionInstall  = "InstallCertificate"
	actionReserve  = "ReserveNow"
	actionList     = "SendLocalList"
	actionAvail    = "ChangeAvailability"
	actionUnlock   = "UnlockConnector"
	actionIDs      = "GetInstalledCertificateIds"
	actionRemote   = "RemoteStartTransaction"
	actionExtended = "ExtendedTriggerMessage"
)

// commandCase is a step of Octane, and the command that tcsms gets for it.
type commandCase struct {
	action, payload string
	shared, body    string
}

// commands16 are requests of OCPP 1.6 that OCPP 2.1 writes in another way.
//
//nolint:funlen,revive // a table: one case per message is long
func commands16() []commandCase {
	return []commandCase{
		{
			actionRemote, `{"connectorId":1,"idTag":"CARD-1"}`,
			actionStart, `{"evseId":1,"idToken":` + card +
				`,"remoteStartId":1}`,
		},
		{
			actionRemote,
			`{"idTag":"CARD-1","chargingProfile":{"chargingProfileId":7,` +
				`"stackLevel":0,"chargingProfilePurpose":"TxProfile",` +
				`"chargingProfileKind":"Relative","chargingSchedule":{` +
				`"chargingRateUnit":"A","chargingSchedulePeriod":[` +
				`{"startPeriod":0,"limit":16.0}]}}}`,
			actionStart,
			`{"chargingProfile":{"chargingProfileKind":"Relative",` +
				`"chargingProfilePurpose":"TxProfile","chargingSchedule":[{` +
				`"chargingRateUnit":"A","chargingSchedulePeriod":[` +
				`{"limit":16.0,"startPeriod":0}],"id":1}],"id":7,` +
				`"stackLevel":0},"idToken":` + card + `,"remoteStartId":1}`,
		},
		{
			"RemoteStopTransaction", `{"transactionId":4182}`,
			"RequestStopTransaction", `{"transactionId":"4182"}`,
		},
		{
			actionAvail, `{"connectorId":2,"type":"Inoperative"}`,
			actionAvail, `{"evse":{"id":2},"operationalStatus":"Inoperative"}`,
		},
		{
			actionAvail, `{"connectorId":0,"type":"Operative"}`,
			actionAvail, `{"operationalStatus":"Operative"}`,
		},
		{
			actionUnlock, `{"connectorId":2}`,
			actionUnlock, `{"connectorId":1,"evseId":2}`,
		},
		{
			actionReserve,
			`{"connectorId":1,"expiryDate":"2027-01-31T08:00:00Z",` +
				`"idTag":"CARD-1","parentIdTag":"CARD-1","reservationId":5}`,
			actionReserve,
			`{"evseId":1,"expiryDateTime":"2027-01-31T08:00:00Z",` +
				`"groupIdToken":` + card + `,"id":5,"idToken":` + card + `}`,
		},
		{
			actionReserve,
			`{"connectorId":0,"expiryDate":"2027-01-31T08:00:00Z",` +
				`"idTag":"CARD-1","reservationId":5}`,
			actionReserve,
			`{"expiryDateTime":"2027-01-31T08:00:00Z","id":5,"idToken":` +
				card + `}`,
		},
		{
			actionList,
			`{"listVersion":3,"updateType":"Full","localAuthorizationList":` +
				`[{"idTag":"CARD-1","idTagInfo":{"status":"Accepted",` +
				`"expiryDate":"2027-01-31T08:00:00Z",` +
				`"parentIdTag":"CARD-1"}},{"idTag":"CARD-1"}]}`,
			actionList,
			`{"localAuthorizationList":[{"idToken":` + card +
				`,"idTokenInfo":{"cacheExpiryDateTime":` +
				`"2027-01-31T08:00:00Z","groupIdToken":` + card +
				`,"status":"Accepted"}},{"idToken":` + card + `}],` +
				`"updateType":"Full","versionNumber":3}`,
		},
		{
			"GetCompositeSchedule",
			`{"connectorId":0,"duration":300,"chargingRateUnit":"A"}`,
			"GetCompositeSchedule",
			`{"chargingRateUnit":"A","duration":300,"evseId":0}`,
		},
		{
			actionProfile,
			`{"connectorId":1,"csChargingProfiles":{"chargingProfileId":7,` +
				`"transactionId":4182,"stackLevel":0,` +
				`"chargingProfilePurpose":"ChargePointMaxProfile",` +
				`"chargingSchedule":{"chargingRateUnit":"A"}}}`,
			actionProfile,
			`{"chargingProfile":{"chargingProfilePurpose":` +
				`"ChargingStationMaxProfile","chargingSchedule":[` +
				`{"chargingRateUnit":"A","id":1}],"id":7,"stackLevel":0,` +
				`"transactionId":"4182"},"evseId":1}`,
		},
		{
			actionClear, `{"id":7}`,
			actionClear, `{"chargingProfileId":7}`,
		},
		{
			actionClear,
			`{"connectorId":0,"stackLevel":0,` +
				`"chargingProfilePurpose":"ChargePointMaxProfile"}`,
			actionClear,
			`{"chargingProfileCriteria":{"chargingProfilePurpose":` +
				`"ChargingStationMaxProfile","evseId":0,"stackLevel":0}}`,
		},
		{
			actionTrigger, `{"requestedMessage":"MeterValues","connectorId":1}`,
			actionTrigger, `{"evse":{"id":1},"requestedMessage":"MeterValues"}`,
		},
		{
			actionExtended,
			`{"requestedMessage":"SignChargePointCertificate"}`,
			actionTrigger,
			`{"requestedMessage":"SignChargingStationCertificate"}`,
		},
		{
			actionExtended,
			`{"requestedMessage":"LogStatusNotification"}`,
			actionTrigger, `{"requestedMessage":"LogStatusNotification"}`,
		},
		{
			actionUpdate,
			`{"location":"ftp://f","retries":2,` +
				`"retrieveDate":"2027-01-31T08:00:00Z"}`,
			actionUpdate,
			`{"firmware":{"location":"ftp://f",` +
				`"retrieveDateTime":"2027-01-31T08:00:00Z"},` +
				`"requestId":1,"retries":2}`,
		},
		{
			"SignedUpdateFirmware",
			`{"firmware":{"location":"ftp://f"},"requestId":9}`,
			actionUpdate, `{"firmware":{"location":"ftp://f"},"requestId":9}`,
		},
		{
			actionInstall,
			`{"certificate":"PEM",` +
				`"certificateType":"CentralSystemRootCertificate"}`,
			actionInstall,
			`{"certificate":"PEM","certificateType":"CSMSRootCertificate"}`,
		},
		{
			actionIDs,
			`{"certificateType":"ManufacturerRootCertificate"}`,
			actionIDs,
			`{"certificateType":["ManufacturerRootCertificate"]}`,
		},
	}
}

// unchanged are requests that go to tcsms as they are: the ones of OCPP 2.x,
// the ones that both versions write in the same way, and text that is not one
// JSON object, which tcsms refuses.
func unchanged() map[string][]string {
	return map[string][]string{
		"ClearCache": {noFields},
		actionReset:  {payloadReset, `{"type":"OnIdle","evseId":1}`},
		"DataTransfer": {
			`{"vendorId":"com.example"}`,
		},
		"ChangeConfiguration": {`{"key":"K","value":"1"}`},
		"GetLog": {
			`{"logType":"SecurityLog","requestId":1,` +
				`"log":{"remoteLocation":"ftp://f"}}`,
		},
		actionStart: {
			`{"idToken":` + card + `,"remoteStartId":4}`,
		},
		actionAvail: {
			`{"operationalStatus":"Operative","evse":{"id":1}}`,
		},
		actionUnlock:  {`{"connectorId":2,"evseId":1}`},
		actionReserve: {`{"idToken":` + card + `,"id":5}`},
		actionList:    {`{"versionNumber":3,"updateType":"Full"}`},
		actionProfile: {`{"evseId":0,"chargingProfile":{"id":7}}`},
		actionClear: {
			noFields, `{"chargingProfileCriteria":{"evseId":1}}`,
		},
		actionTrigger: {`{"requestedMessage":"Heartbeat"}`},
		"RemoteStopTransaction": {
			`{"transactionId":4182}garbage`,
			`{"transactionId":4182}{"transactionId":4183}`,
		},
		actionUpdate: {
			`{"requestId":3,"firmware":{"location":"ftp://f"}}`,
		},
		actionInstall: {
			`{"certificate":"P","certificateType":"V2GRootCertificate"}`,
		},
		actionIDs: {
			noFields, `{"certificateType":["V2GRootCertificate"]}`,
		},
		actionRemote: {`[1]`, `{`},
	}
}

// sent returns the request that tcsms gets for the step of Octane.
func sent(t *testing.T, action, payload string) string {
	t.Helper()

	api := newCommandAPI(http.StatusOK, nil)
	target := newCommandTarget(t, api, make(chan outcome, commandBuffer))

	err := target.SendCommand(
		t.Context(), stationID, action, json.RawMessage(payload),
	)
	if err != nil {
		t.Fatalf("%s %s: %v", action, payload, err)
	}

	return <-api.seen
}

// Octane writes a request in the OCPP version of the station. tcsms takes the
// form of OCPP 2.1 for every version.
func TestSendCommand16(t *testing.T) {
	t.Parallel()

	for _, test := range commands16() {
		want := request(
			http.MethodPost, pathCommands+test.shared, test.body,
		)

		if got := sent(t, test.action, test.payload); got != want {
			t.Errorf("%s %s:\n got %s\nwant %s",
				test.action, test.payload, got, want)
		}
	}
}

func TestSendCommandUnchanged(t *testing.T) {
	t.Parallel()

	for action, payloads := range unchanged() {
		for _, payload := range payloads {
			want := request(http.MethodPost, pathCommands+action, payload)

			if got := sent(t, action, payload); got != want {
				t.Errorf("got %s; want %s", got, want)
			}
		}
	}
}

// The engine sends TriggerMessage for the messages that TriggerMessage can ask
// for, so the adapter can't make it send ExtendedTriggerMessage for one.
func TestSendCommandExtendedTrigger(t *testing.T) {
	t.Parallel()

	target := newCommandTarget(
		t, newCommandAPI(http.StatusOK, nil), make(chan outcome, commandBuffer),
	)

	err := target.SendCommand(
		t.Context(), stationID, actionExtended,
		json.RawMessage(`{"requestedMessage":"Heartbeat"}`),
	)
	if !errors.Is(err, control.ErrNotSupported) {
		t.Errorf(errFmt, err, control.ErrNotSupported)
	}
}

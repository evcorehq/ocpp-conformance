//go:build e2e

package strict_test

import (
	"cmp"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// pemCertificate is a JSON string with a certificate in PEM format. Its content
// is an empty ASN.1 sequence, because the engine does not read it.
const pemCertificate = `"-----BEGIN CERTIFICATE-----\nMAA=\n` +
	`-----END CERTIFICATE-----\n"`

// forbidden is a command that the spec does not allow.
type forbidden struct {
	// command and payload are the command of the CSMS.
	command, payload string
	// allowed is a payload of the same command that the spec allows. It shows
	// that the engine refuses the other one for its content.
	allowed string
	// action is the Action on the wire.
	action string
	// answer is what the station answers to the allowed one. It is empty for
	// status Accepted.
	answer string
	// holds is a text that the allowed one must still have on the wire.
	holds string
}

// neverSent gives the engine a command that the spec allows and then one that it
// does not. The station gets only the first one, and then the next command.
func neverSent(command forbidden) func(*probe) {
	return func(p *probe) {
		one := accepted(p)

		one.command(command.command, command.allowed)
		got := one.gets(command.action, cmp.Or(command.answer, statusAccepted))
		if !holds(got.text, command.holds) {
			p.fatalf("the station got another value: %s", got.text)
		}

		err := <-one.command(command.command, command.payload)
		if err == nil || !strings.Contains(err.Error(), "400 Bad Request") {
			p.fatalf("%s %s: got %v, want HTTP 400",
				command.command, command.payload, err)
		}

		one.command("ClearCache", `{}`)
		one.gets("ClearCache", statusAccepted)
	}
}

// holds reports whether a value of the frame text has want. It decodes the text,
// because JSON can write one text in more than one way.
func holds(text, want string) bool {
	var values []any

	err := json.Unmarshal([]byte(text), &values)

	return err == nil && strings.Contains(fmt.Sprint(values...), want)
}

// gets ends the check when the next CALL has another Action, answers it, and
// returns it.
func (s *station) gets(action, answer string) frame {
	got := s.want(action)
	if got.action != action {
		s.probe.fatalf("want %s, but the station got %s", action, got.text)
	}

	s.answer(got, answer)

	return got
}

// sendsIt is the fault of a CSMS that sends the command all the same.
func sendsIt(command forbidden) fault {
	return fault{receive: func(text string) []string {
		if !strings.Contains(text, `"ClearCache"`) {
			return []string{text}
		}

		return []string{
			`[2,"forbidden","` + command.action + `",` + command.payload + `]`,
			text,
		}
	}}
}

// signedFirmware is the command for a SignedUpdateFirmware.req without one of
// its fields.
func signedFirmware(missing string) forbidden {
	const (
		place = `{"requestId":1,"firmware":{` +
			`"location":"https://example.com/fw",` +
			`"retrieveDateTime":"2027-01-02T00:00:00Z",`
		certificate = `"signingCertificate":` + pemCertificate
		signature   = `"signature":"c2ln"`
	)

	present := certificate
	if missing == "signingCertificate" {
		present = signature
	}

	return forbidden{
		command: "UpdateFirmware",
		payload: place + present + `,"` + missing + `":""}}`,
		allowed: place + certificate + `,` + signature + `}}`,
		action:  "SignedUpdateFirmware",
	}
}

// TestUnsignedFirmwareIsNeverSent checks the two fields that let the Charge
// Point verify its new firmware.
func TestUnsignedFirmwareIsNeverSent(t *testing.T) {
	noCertificate := signedFirmware("signingCertificate")
	noSignature := signedFirmware("signature")

	prove(t, rule{
		version: ocpp16, source: "L01.FR.11",
		text: "For security purposes the Central System SHALL include the " +
			"Firmware Signing certificate (see Keys used in OCPP) in the " +
			"SignedUpdateFirmware.req.",
		check: neverSent(noCertificate), fault: sendsIt(noCertificate),
	}, rule{
		version: ocpp16, source: "L01.FR.09",
		text: "Firmware updates SHALL be digitally protected to ensure " +
			"authenticity and to provide proof of origin.",
		check: neverSent(noSignature), fault: sendsIt(noSignature),
	})
}

// TestWrongDERControlIsNeverSent checks the DER controls that the CSMS must not
// send: a default with a schedule, and the curve that is no control.
func TestWrongDERControlIsNeverSent(t *testing.T) {
	const (
		noSchedule = "CSMS SHALL not send a SetDERControlRequest that has " +
			"isdefault = true for a control that has a startTime and/or " +
			"duration field"
		noControl = "Not valid as a DER control! The PowerMonitoringMustTrip " +
			"DER control only exists as part of a LimitMaxDischarge DER " +
			"control. It cannot be defined stand-alone."
		set   = "SetDERControl"
		curve = `{"priority":1,"yUnit":"Not_Applicable",` +
			`"curveData":[{"x":1,"y":1}]`
		limit = `{"controlId":"C1","isDefault":true,` +
			`"controlType":"LimitMaxDischarge","limitMaxDischarge":{` +
			`"priority":1,"pctMaxDischargePower":50,` +
			`"powerMonitoringMustTrip":` + curve
		alone = `"controlType":"PowerMonitoringMustTrip"`
	)

	var rules []rule

	for _, one := range []struct {
		source, text string
		command      forbidden
	}{
		{"R04.FR.12, start of a nested curve", noSchedule, forbidden{
			command: set, action: set, allowed: limit + `}}}`,
			payload: limit + `,"startTime":"2027-01-02T00:00:00Z"}}}`,
		}},
		{"R04.FR.12, duration of a nested curve", noSchedule, forbidden{
			command: set, action: set, allowed: limit + `}}}`,
			payload: limit + `,"duration":60}}}`,
		}},
		{"errata 2026-09, item 2.30, SetDERControl", noControl, forbidden{
			command: set, action: set, allowed: limit + `}}}`,
			payload: `{"controlId":"C1","isDefault":true,` + alone +
				`,"curve":` + curve + `}}`,
		}},
		{"errata 2026-09, item 2.30, GetDERControl", noControl, forbidden{
			command: "GetDERControl", action: "GetDERControl",
			allowed: `{"requestId":1}`, payload: `{"requestId":1,` + alone + `}`,
		}},
		{"errata 2026-09, item 2.30, ClearDERControl", noControl, forbidden{
			command: "ClearDERControl", action: "ClearDERControl",
			allowed: `{"isDefault":true}`, payload: `{"isDefault":true,` + alone + `}`,
		}},
	} {
		rules = append(rules, rule{
			version: ocpp21, source: one.source, text: one.text,
			check: neverSent(one.command), fault: sendsIt(one.command),
		})
	}

	prove(t, rules...)
}

// TestHalfSignedFirmwareIsNeverSent checks a firmware with a signature and no
// certificate, and the reverse. A firmware with neither is another use case
// (L02), which the spec allows.
func TestHalfSignedFirmwareIsNeverSent(t *testing.T) {
	const (
		open = `{"requestId":1,"firmware":{` +
			`"location":"https://example.com/fw",` +
			`"retrieveDateTime":"2027-01-02T00:00:00Z"`
		certificate = `,"signingCertificate":` + pemCertificate
		signature   = `,"signature":"c2ln"`
		update      = "UpdateFirmware"
	)

	half := func(field string) forbidden {
		return forbidden{
			command: update, action: update, answer: statusAccepted,
			allowed: open + certificate + signature + `}}`,
			payload: open + field + `}}`,
		}
	}

	var rules []rule

	for _, version := range releases2x() {
		rules = append(rules, rule{
			version: version, source: "L01.FR.11",
			text: "For security purposes the CSMS SHALL include the Firmware " +
				"Signing certificate (see Keys used in OCPP) in the " +
				"UpdateFirmwareRequest.",
			check: neverSent(half(signature)), fault: sendsIt(half(signature)),
		}, rule{
			version: version, source: "L01.FR.09",
			text: "Firmware updates SHALL be digitally protected to ensure " +
				"authenticity and to provide proof of origin.",
			check: neverSent(half(certificate)),
			fault: sendsIt(half(certificate)),
		})
	}

	prove(t, rules...)
}

// TestVariableIsSetOnce checks a variable that is in one request twice, when
// one entry has an empty instance and the other one has none. Both mean the
// same (B06.FR.15). The allowed request has an empty instance too, and two
// entries, but for two variables.
func TestVariableIsSetOnce(t *testing.T) {
	const (
		set       = "SetVariables"
		open      = `{"setVariableData":[{"attributeValue":"300",`
		next      = `,{"attributeValue":"600",`
		heartbeat = `"variable":{"name":"HeartbeatInterval"}}`
		none      = `"component":{"name":"OCPPCommCtrlr"},` + heartbeat
		empty     = `"component":{"name":"OCPPCommCtrlr","instance":""},` +
			heartbeat
		other = `"component":{"name":"OCPPCommCtrlr"},` +
			`"variable":{"name":"OfflineThreshold"}}`
		stored = `{"attributeStatus":"Accepted",`
	)

	twice := forbidden{
		command: set, action: set,
		allowed: open + empty + next + other + `]}`,
		payload: open + none + next + empty + `]}`,
		answer: `{"setVariableResult":[` + stored + empty + `,` +
			stored + other + `]}`,
	}

	var rules []rule

	for _, version := range releases2x() {
		rules = append(rules, rule{
			version: version, source: "B05.FR.13, empty instance",
			text: "The CSMS SHALL NOT include multiple SetVariableData " +
				"elements, in a single SetVariablesRequest, with the same " +
				"Component, Variable and AttributeType combination.",
			check: neverSent(twice), fault: sendsIt(twice),
		})
	}

	prove(t, rules...)
}

// releases2x returns the versions with the messages of OCPP 2.x.
func releases2x() []string {
	return []string{ocpp201, ocpp21}
}

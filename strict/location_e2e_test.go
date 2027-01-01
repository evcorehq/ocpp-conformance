//go:build e2e

package strict_test

import "testing"

// The texts of the spec for a location that the station reads or writes.
const (
	diagnosticsPlace = "This contains the location (directory) where the " +
		"diagnostics file shall be uploaded to."
	firmwarePlace = "This contains a string containing a URI pointing to a " +
		"location from which to retrieve the firmware."
	firmwareOrigin = "URI defining the origin of the firmware."
	logPlace       = "The URL of the location at the remote system where the " +
		"log should be stored."
)

// TestOnlyURIsAreSentAsLocation checks each request that names a place for a
// file. It gives the engine a URI, which must arrive, and then a text that is
// no URI, which must not.
func TestOnlyURIsAreSentAsLocation(t *testing.T) {
	const (
		firmware = `{"requestId":1,"firmware":{` +
			`"retrieveDateTime":"2027-01-02T00:00:00Z","location":`
		log = `{"logType":"SecurityLog","requestId":1,"log":{` +
			`"remoteLocation":`
		publish = `{"requestId":1,` +
			`"checksum":"d41d8cd98f00b204e9800998ecf8427e","location":`
	)

	signed := `,"signature":"c2ln","signingCertificate":` + pemCertificate

	var rules []rule

	for _, each := range []struct {
		version, source, text string
		command               forbidden
	}{
		{
			ocpp16, "section 6.25", diagnosticsPlace,
			withText("GetDiagnostics", `{"location":`, `}`).answers(`{}`),
		},
		{
			ocpp16, "section 6.55", firmwarePlace,
			withText("UpdateFirmware", firmware, `}}`).answers(`{}`),
		},
		{
			ocpp16, "Security Whitepaper section 6.9", firmwareOrigin,
			withText("UpdateFirmware", firmware, signed+`}}`).
				as("SignedUpdateFirmware"),
		},
		{
			ocpp16, "Security Whitepaper section 6.14", logPlace,
			withText("GetLog", log, `}}`),
		},
		{
			ocpp201, "Part 2 section 2.24", firmwareOrigin,
			withText("UpdateFirmware", firmware, `}}`),
		},
		{
			ocpp201, "Part 2 section 2.29", logPlace,
			withText("GetLog", log, `}}`),
		},
		{
			ocpp201, "Part 2 section 1.41.1", firmwarePlace,
			withText("PublishFirmware", publish, `}`),
		},
		{
			ocpp21, "Part 2 section 2.48", firmwareOrigin,
			withText("UpdateFirmware", firmware, `}}`),
		},
		{
			ocpp21, "Part 2 section 2.65", logPlace,
			withText("GetLog", log, `}}`),
		},
		{
			ocpp21, "Part 2 section 1.60.1", firmwarePlace,
			withText("PublishFirmware", publish, `}`),
		},
	} {
		rules = append(rules, rule{
			version: each.version, source: each.source, text: each.text,
			check: neverSent(each.command), fault: sendsIt(each.command),
		})
	}

	prove(t, rules...)
}

// withText is a command with a URI between open and end, and the same command
// with a text that is no URI in its place.
func withText(command, open, end string) forbidden {
	return forbidden{
		command: command, action: command,
		allowed: open + `"ftp://files.example/a"` + end,
		payload: open + `"not a url at all"` + end,
		answer:  statusAccepted, holds: "ftp://files.example/a",
	}
}

// answers returns the command with another answer of the station.
func (f forbidden) answers(payload string) forbidden {
	f.answer = payload

	return f
}

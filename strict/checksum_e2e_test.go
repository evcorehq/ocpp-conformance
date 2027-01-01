//go:build e2e

package strict_test

import "testing"

// TestOnlyMD5ChecksumsAreSent checks the two requests with the checksum of a
// firmware. It gives the engine a checksum of 32 hexadecimal digits, which must
// arrive, and then a shorter one, which must not.
func TestOnlyMD5ChecksumsAreSent(t *testing.T) {
	const text = "The MD5 checksum over the entire firmware file as a " +
		"hexadecimal string of length 32."

	publish := checksumIn("PublishFirmware",
		`{"requestId":1,"location":"https://example.com/fw","checksum":`)
	unpublish := checksumIn("UnpublishFirmware", `{"checksum":`)
	unpublish.answer = `{"status":"Unpublished"}`

	var rules []rule

	for _, each := range []struct {
		version, source string
		command         forbidden
	}{
		{ocpp201, "Part 2 section 1.41.1, checksum", publish},
		{ocpp201, "Part 2 section 1.63.1", unpublish},
		{ocpp21, "Part 2 section 1.60.1, checksum", publish},
		{ocpp21, "Part 2 section 1.87.1", unpublish},
	} {
		rules = append(rules, rule{
			version: each.version, source: each.source, text: text,
			check: neverSent(each.command), fault: sendsIt(each.command),
		})
	}

	prove(t, rules...)
}

// checksumIn is a command with an MD5 checksum after open, and the same command
// with a checksum that lacks its last digit.
func checksumIn(command, open string) forbidden {
	const digits = "d41d8cd98f00b204e9800998ecf8427"

	return forbidden{
		command: command, action: command,
		allowed: open + `"` + digits + `e"}`,
		payload: open + `"` + digits + `"}`,
		answer:  statusAccepted, holds: digits + "e",
	}
}

// TestOnlyVoltVarHasReactivePowerParams checks a DER control. Its curve has
// the parameters of VoltVar, first for VoltVar and then for WattVar.
func TestOnlyVoltVarHasReactivePowerParams(t *testing.T) {
	const (
		set   = "SetDERControl"
		curve = `,"curve":{"priority":1,"yUnit":"PctMaxVar",` +
			`"curveData":[{"x":1,"y":1}],"reactivePowerParams":{"vRef":97}}}`
	)

	open := `{"controlId":"C1","isDefault":true,"controlType":`
	command := forbidden{
		command: set, action: set,
		allowed: open + `"VoltVar"` + curve,
		payload: open + `"WattVar"` + curve,
		answer:  statusAccepted, holds: "VoltVar",
	}

	prove(t, rule{
		version: ocpp21, source: "Part 2 section 2.82",
		text: "Only for VoltVar curve: The nominal ac voltage (rms) " +
			"adjustment to the voltage curve points for Volt-Var curves " +
			"(percentage).",
		check: neverSent(command), fault: sendsIt(command),
	})
}

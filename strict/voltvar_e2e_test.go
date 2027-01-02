//go:build e2e

package strict_test

import "testing"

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
		answer:  statusAccepted, holds: "reactivePowerParams:map[vRef:97]",
	}

	prove(t, rule{
		version: ocpp21, source: "Part 2 section 2.82",
		text: "Only for VoltVar curve: The nominal ac voltage (rms) " +
			"adjustment to the voltage curve points for Volt-Var curves " +
			"(percentage).",
		check: neverSent(command), fault: sendsIt(command),
	})
}

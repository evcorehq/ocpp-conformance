//go:build e2e

package strict_test

import "testing"

// TestIntegersWithZeroFraction checks that the CSMS reads an integer such as
// 1.0. The JSON schemas of OCPP 2.0.1 and 2.1 are of draft 6, where a number
// with a zero fraction is an integer. A pending station sends it in the message
// that the CSMS asked for. The same message of another EVSE must not get in, so
// the CSMS does not just skip the number.
func TestIntegersWithZeroFraction(t *testing.T) {
	const (
		action = "StatusNotification"
		code   = "SecurityError"
		text   = "unless it has been instructed by the CSMS to do so, using " +
			"one of the following messages: TriggerMessageRequest, " +
			"GetBaseReportRequest, GetReportRequest."
		status = `{"timestamp":"2026-12-25T10:00:00Z",` +
			`"connectorStatus":"Available","connectorId":1,"evseId":`
	)

	var rules []rule

	for _, version := range []string{ocpp201, ocpp21} {
		for _, evse := range []string{"1.0", "1e0"} {
			rules = append(rules, rule{
				version: version,
				source:  "B02.FR.02, evseId " + evse,
				text:    text,
				check: func(p *probe) {
					one := asksForStatus(p)
					one.refused(action, status+`2.0}`, code)
					one.result(action, status+evse+`}`)
				},
				fault: replace(code, "GenericError"),
			})
		}
	}

	prove(t, rules...)
}

// asksForStatus boots a pending station, which accepts a trigger for the status
// of connector 1 of EVSE 1.
func asksForStatus(p *probe) *station {
	one := connect(p, "pending")
	if got := one.boot(); got != "Pending" {
		p.fatalf("boot: got status %s, want Pending", got)
	}

	one.command("TriggerMessage", `{"requestedMessage":"StatusNotification",`+
		`"evse":{"id":1,"connectorId":1}}`)
	one.answer(one.want("TriggerMessage"), statusAccepted)

	return one
}

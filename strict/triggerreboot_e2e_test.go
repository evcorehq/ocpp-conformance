//go:build e2e

package strict_test

import "testing"

// valuesOf is a MeterValuesRequest of the EVSE, outside a transaction.
func valuesOf(evse string) string {
	return `{"evseId":` + evse + `,"meterValue":[{"timestamp":"` + now() +
		`","sampledValue":[{"value":1}]}]}`
}

// rebootsAfterTrigger triggers the MeterValues of every EVSE of an accepted
// station, and the station accepts that. The EVSEs in sent send them. Then
// the station reboots and gets Pending.
func rebootsAfterTrigger(p *probe, sent ...string) *station {
	one := accepted(p)
	done := one.command("TriggerMessage", `{"requestedMessage":"MeterValues"}`)

	request := one.want("TriggerMessage")
	if request.action != "TriggerMessage" {
		p.fatalf("got %s, want a TriggerMessage", request.text)
	}

	one.answer(request, statusAccepted)

	// The engine has read the answer before the connection closes.
	err := <-done
	if err != nil {
		p.fatalf("command: %v", err)
	}

	for _, evse := range sent {
		one.result("MeterValues", valuesOf(evse))
	}

	one.mustWait()

	_ = one.socket.CloseNow()

	next, status, err := dial(p, one.id, p.version)
	if err != nil {
		p.fatalf("connect again: HTTP %d: %v", status, err)
	}

	if got := next.boot(); got != "Pending" {
		p.fatalf("boot: got status %s, want Pending", got)
	}

	return next
}

// TestTriggerBeforeReboot checks what a trigger of an accepted station allows
// after a reboot into Pending. It allows nothing when the station answered it
// before. It still allows the message of each EVSE when the station did not:
// the CSMS asked for it, and the text has no limit in time.
func TestTriggerBeforeReboot(t *testing.T) {
	const (
		first, second = "1", "2"
		action        = "MeterValues"
		code          = "SecurityError"
	)

	var rules []rule

	for _, version := range []string{ocpp201, ocpp21} {
		rules = append(rules, rule{
			version: version,
			source:  "B02.FR.09, trigger answered while Accepted",
			text: "The CSMS SHALL respond with RPC Framework: CALLERROR: " +
				"SecurityError.",
			check: func(p *probe) {
				one := rebootsAfterTrigger(p, first)
				one.refused(action, valuesOf(first), code)
				one.refused(action, valuesOf(second), code)
			},
			fault: replace(code, "GenericError"),
		}, rule{
			version: version, source: "B02.FR.09, trigger not answered yet",
			text: "a message triggered by one of the following messages: " +
				"TriggerMessageRequest, GetBaseReportRequest, " +
				"GetReportRequest.",
			check: func(p *probe) {
				one := rebootsAfterTrigger(p)
				one.result(action, valuesOf(first))
				one.result(action, valuesOf(second))
			},
			fault: fault{receive: refuseAnswer},
		})
	}

	prove(t, rules...)
}

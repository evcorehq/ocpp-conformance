//go:build e2e

package strict_test

import "testing"

// valuesOf is a MeterValuesRequest of the EVSE, outside a transaction.
func valuesOf(evse string) string {
	return `{"evseId":` + evse + `,"meterValue":[{"timestamp":"` + now() +
		`","sampledValue":[{"value":1}]}]}`
}

// eventBefore is a TransactionEventRequest of one transaction. more holds the
// fields that differ.
func eventBefore(eventType, number, more string) string {
	return `{"eventType":"` + eventType + `","timestamp":"` + now() +
		`","triggerReason":"Trigger","seqNo":` + number +
		`,"transactionInfo":{"transactionId":"before-reboot"}` + more + `}`
}

// rebootsAfterTrigger triggers the message of every EVSE of an accepted
// station, and the station accepts that. It sends the message with each payload
// in sent. Then the station reboots and gets Pending.
func rebootsAfterTrigger(p *probe, message string, sent ...string) *station {
	one := accepted(p)
	done := one.command(
		"TriggerMessage", `{"requestedMessage":"`+message+`"}`,
	)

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

	for _, payload := range sent {
		one.result(message, payload)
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
// after a reboot into Pending. It allows nothing to an EVSE that answered it
// before. It still allows the message of each EVSE that did not: the CSMS asked
// for it, and the text has no limit in time.
//
// The text does not say what an EVSE may send when only another one answered.
// So no rule here asks for that.
func TestTriggerBeforeReboot(t *testing.T) {
	const (
		first, second = "1", "2"
		values        = "MeterValues"
		event         = "TransactionEvent"
		code          = "SecurityError"
		onFirst       = `,"evse":{"id":1}`
		must          = "The CSMS SHALL respond with RPC Framework: " +
			"CALLERROR: SecurityError."
	)

	var rules []rule

	for _, version := range []string{ocpp201, ocpp21} {
		rules = append(rules, rule{
			version: version, text: must,
			source: "B02.FR.09, trigger answered while Accepted",
			check: func(p *probe) {
				one := rebootsAfterTrigger(
					p, values, valuesOf(first), valuesOf(second),
				)
				one.refused(values, valuesOf(first), code)
				one.refused(values, valuesOf(second), code)
			},
			fault: replace(code, "GenericError"),
		}, rule{
			// Only the first event of a transaction must name the EVSE
			// (E01.FR.16). The CSMS knows it from there.
			version: version, text: must,
			source: "B02.FR.09, event without the EVSE that answered",
			check: func(p *probe) {
				one := rebootsAfterTrigger(p, event,
					eventBefore("Started", "0", onFirst),
					eventBefore("Updated", "1", onFirst),
				)
				one.refused(event, eventBefore("Updated", "2", ""), code)
			},
			fault: replace(code, "GenericError"),
		}, rule{
			version: version, source: "B02.FR.09, trigger not answered yet",
			text: "a message triggered by one of the following messages: " +
				"TriggerMessageRequest, GetBaseReportRequest, " +
				"GetReportRequest.",
			check: func(p *probe) {
				one := rebootsAfterTrigger(p, values)
				one.result(values, valuesOf(first))
				one.result(values, valuesOf(second))
			},
			fault: fault{receive: refuseAnswer},
		})
	}

	prove(t, rules...)
}

//go:build e2e

package strict_test

import "testing"

// eventOf is the TransactionEventRequest that a trigger asks for, with the
// fields that F06.FR.07 names. The EVSE may be empty: only the first event after
// the EV connected must have it (E01.FR.16).
func eventOf(transaction, seqNo, evse string) string {
	const at = `"timestamp":"2026-12-25T10:00:00Z"`

	return `{"eventType":"Updated",` + at + `,"triggerReason":"Trigger",` +
		`"seqNo":` + seqNo + `,"transactionInfo":{"transactionId":"` +
		transaction + `","chargingState":"Charging"},"meterValue":[{` + at +
		`,"sampledValue":[{"value":1}]}]` + evse + `}`
}

// asksForEvents boots a pending station, which accepts a trigger for the
// TransactionEventRequest of every EVSE.
func asksForEvents(p *probe) *station {
	one := connect(p, "pending")
	if got := one.boot(); got != "Pending" {
		p.fatalf("boot: got status %s, want Pending", got)
	}

	one.command("TriggerMessage", `{"requestedMessage":"TransactionEvent"}`)
	one.answer(one.want("TriggerMessage"), statusAccepted)

	return one
}

// TestTriggerForEachTransaction checks which events a trigger for every EVSE
// lets a pending station send: one of each transaction, because an EVSE has one
// transaction at a time.
func TestTriggerForEachTransaction(t *testing.T) {
	const (
		event  = "TransactionEvent"
		code   = "SecurityError"
		refuse = "The CSMS SHALL respond with RPC Framework: " +
			"CALLERROR: SecurityError."
		every = "The Charging Station SHALL interpret this as \"for all " +
			"allowed evse values\"."
		first = `,"evse":{"id":1,"connectorId":1}`
	)

	var rules []rule

	for _, version := range []string{ocpp201, ocpp21} {
		for name, evse := range map[string]string{
			"no evse": "", "evse in the first event": first,
		} {
			rules = append(rules, rule{
				version: version,
				source:  "B02.FR.09, TransactionEvent twice, " + name,
				text:    refuse,
				check: func(p *probe) {
					asked := asksForEvents(p)
					asked.result(event, eventOf("one", "1", evse))
					asked.refused(event, eventOf("one", "2", ""), code)
				},
				fault: replace(code, "GenericError"),
			})
		}

		rules = append(rules, rule{
			version: version,
			source:  "F06.FR.11, TransactionEvent of two EVSEs",
			text:    every,
			check: func(p *probe) {
				asked := asksForEvents(p)
				asked.result(event, eventOf("one", "1", ""))
				asked.result(event, eventOf("two", "1", ""))
			},
			fault: fault{receive: refuseAnswer},
		})
	}

	prove(t, rules...)
}

// sendsForBothTriggers boots a pending station, which accepts a trigger for the
// event of EVSE 2 and then one for the event of every EVSE. It sends the three
// events, and the one of EVSE 1 first.
func sendsForBothTriggers(p *probe) {
	one := connect(p, "pending")
	if got := one.boot(); got != "Pending" {
		p.fatalf("boot: got status %s, want Pending", got)
	}

	for _, evse := range []string{`,"evse":{"id":2}`, ""} {
		one.command("TriggerMessage",
			`{"requestedMessage":"TransactionEvent"`+evse+`}`)
		one.answer(one.want("TriggerMessage"), statusAccepted)
	}

	const event = "TransactionEvent"

	one.result(event, eventOf("one", "1", ""))
	one.result(event, eventOf("two", "1", ""))
	one.result(event, eventOf("two", "2", ""))
}

// TestTwoTriggersForEvents checks that a pending station can send every event
// that two triggers asked for, also when the events do not say their EVSE.
func TestTwoTriggersForEvents(t *testing.T) {
	var rules []rule

	for _, version := range []string{ocpp201, ocpp21} {
		rules = append(rules, rule{
			version: version,
			source:  "B02.FR.02, TransactionEvent of two triggers",
			text: "The Charging Station SHALL NOT send RPC Framework: CALL " +
				"messages (Except BootNotificationRequest) to the CSMS, " +
				"unless it has been instructed by the CSMS to do so, using " +
				"one of the following messages: TriggerMessageRequest, " +
				"GetBaseReportRequest, GetReportRequest.",
			check: sendsForBothTriggers,
			fault: fault{receive: refuseAnswer},
		})
	}

	prove(t, rules...)
}

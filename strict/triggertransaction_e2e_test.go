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

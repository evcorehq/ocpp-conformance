//go:build e2e

package strict_test

import "testing"

// eventOf is a TransactionEventRequest of the transaction. The EVSE may be
// empty: only the first event after the EV connected must have it
// (E01.FR.16).
func eventOf(transaction, seqNo, evse string) string {
	return `{"eventType":"Updated","timestamp":"2026-12-25T10:00:00Z",` +
		`"triggerReason":"Trigger","seqNo":` + seqNo +
		`,"transactionInfo":{"transactionId":"` + transaction + `"}` + evse + `}`
}

// TestTriggerForEachTransaction checks which events a trigger for every EVSE
// lets a pending station send: one of each transaction, because an EVSE has one
// transaction at a time.
func TestTriggerForEachTransaction(t *testing.T) {
	const (
		trigger = "TransactionEvent"
		code    = "SecurityError"
		refuse  = "The CSMS SHALL respond with RPC Framework: " +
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
					asked := asksForCertificate(p, trigger)
					asked.result(trigger, eventOf("one", "1", evse))
					asked.refused(trigger, eventOf("one", "2", ""), code)
				},
				fault: replace(code, "GenericError"),
			})
		}

		rules = append(rules, rule{
			version: version,
			source:  "F06.FR.11, TransactionEvent of two EVSEs",
			text:    every,
			check: func(p *probe) {
				asked := asksForCertificate(p, trigger)
				asked.result(trigger, eventOf("one", "1", ""))
				asked.result(trigger, eventOf("two", "1", ""))
			},
			fault: fault{receive: refuseAnswer},
		})
	}

	prove(t, rules...)
}

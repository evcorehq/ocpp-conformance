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
	one := pendingStation(p)
	triggerEvents(one, "")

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

// triggerEvents makes the station accept a trigger for the event of each EVSE.
// An empty one stands for every EVSE.
func triggerEvents(one *station, evses ...string) {
	for _, evse := range evses {
		one.command("TriggerMessage",
			`{"requestedMessage":"TransactionEvent"`+evse+`}`)
		one.answer(one.want("TriggerMessage"), statusAccepted)
	}
}

// pendingStation boots a station that stays pending.
func pendingStation(p *probe) *station {
	one := connect(p, "pending")
	if got := one.boot(); got != "Pending" {
		p.fatalf("boot: got status %s, want Pending", got)
	}

	return one
}

// sendsForBothTriggers boots a pending station, which accepts a trigger for the
// event of EVSE 2 and then one for the event of every EVSE. It sends the three
// events, and the one of EVSE 1 first.
func sendsForBothTriggers(p *probe) {
	one := pendingStation(p)
	triggerEvents(one, `,"evse":{"id":2}`, "")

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

// TestTriggersOfOtherEVSE checks that a pending station cannot send the event of
// an EVSE that no trigger names. An event without its EVSE came before, so
// nobody can tell which of the two triggers is over.
func TestTriggersOfOtherEVSE(t *testing.T) {
	const (
		event = "TransactionEvent"
		code  = "SecurityError"
	)

	var rules []rule

	for _, version := range []string{ocpp201, ocpp21} {
		rules = append(rules, rule{
			version: version,
			source:  "B02.FR.09, TransactionEvent of an EVSE without a trigger",
			text: "The CSMS SHALL respond with RPC Framework: " +
				"CALLERROR: SecurityError.",
			check: func(p *probe) {
				one := pendingStation(p)
				triggerEvents(one, `,"evse":{"id":1}`, `,"evse":{"id":2}`)

				one.result(event, eventOf("one", "1", ""))
				one.refused(event,
					eventOf("three", "1", `,"evse":{"id":3}`), code)
				one.result(event, eventOf("two", "1", `,"evse":{"id":2}`))
			},
			fault: replace(code, "GenericError"),
		})
	}

	prove(t, rules...)
}

// TestRepeatedEventOfATrigger checks that a pending station can send the event
// of a trigger again, with a new message ID, when it got no answer in time. The
// next event of the transaction is not asked for.
func TestRepeatedEventOfATrigger(t *testing.T) {
	const event = "TransactionEvent"

	var rules []rule

	for _, version := range []string{ocpp201, ocpp21} {
		rules = append(rules, rule{
			version: version,
			source:  "E13.FR.02, repeated TransactionEvent of a trigger",
			text: "The Charging Station SHALL send this message again as long " +
				"as it keeps resulting in a failure to process this message " +
				"and it has not yet encountered as many failures to process " +
				"this message for this message as specified in its " +
				"MessageAttemptsTransactionEvent Configuration Variable.",
			check: func(p *probe) {
				one := pendingStation(p)
				triggerEvents(one, `,"evse":{"id":1}`)

				one.result(event, eventOf("one", "1", ""))
				one.result(event, eventOf("one", "1", ""))
				one.refused(event, eventOf("one", "2", ""), "SecurityError")
			},
			fault: fault{receive: refuseAnswer},
		})
	}

	prove(t, rules...)
}

// TestRepeatedEventAfterOtherMessages checks that a pending station can send
// the event of a trigger again after other messages that the CSMS asked for.
// The next event of the transaction is not asked for.
func TestRepeatedEventAfterOtherMessages(t *testing.T) {
	const event = "TransactionEvent"

	var rules []rule

	for _, version := range []string{ocpp201, ocpp21} {
		rules = append(rules, rule{
			version: version,
			source: "Part 2, E, section 1.3.2, " +
				"repeated TransactionEvent after other messages",
			text: "When delivery of TransactionEventRequest messages fails " +
				"and will be retried later, the result is that " +
				"TransactionEventRequest messages may arrive in the CSMS in " +
				"a different order from the one in which the transaction " +
				"events occurred at the Charging Station.",
			check: func(p *probe) {
				one := pendingStation(p)
				triggerEvents(one, `,"evse":{"id":1}`)
				one.result(event, eventOf("one", "1", ""))

				triggerEvents(one, `,"evse":{"id":2}`)
				one.result(event, eventOf("two", "1", `,"evse":{"id":2}`))

				one.command("TriggerMessage", `{"requestedMessage":"Heartbeat"}`)
				one.answer(one.want("TriggerMessage"), statusAccepted)
				one.result("Heartbeat", `{}`)

				one.result(event, eventOf("one", "1", ""))
				one.refused(event, eventOf("one", "2", ""), "SecurityError")
			},
			fault: fault{receive: refuseAnswer},
		})
	}

	prove(t, rules...)
}

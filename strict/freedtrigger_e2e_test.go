//go:build e2e

package strict_test

import "testing"

// sendsBetween makes an accepted station accept a trigger for the
// TransactionEventRequest of EVSE 1. The station sends an event of the
// transaction "zero" that leaves out the EVSE, reboots and gets Pending. It
// then accepts a trigger for EVSE 2 and sends an event of the transaction
// "one", which leaves out the EVSE too.
func sendsBetween(p *probe) *station {
	const event = "TransactionEvent"

	one := accepted(p)
	asksForEventOf(p, one, "1")
	one.result(event, eventOf("zero", "1", ""))
	one.mustWait()

	_ = one.socket.CloseNow()

	next, status, err := dial(p, one.id, p.version)
	if err != nil {
		p.fatalf("connect again: HTTP %d: %v", status, err)
	}

	if got := next.boot(); got != "Pending" {
		p.fatalf("boot: got status %s, want Pending", got)
	}

	asksForEventOf(p, next, "2")
	next.result(event, eventOf("one", "1", ""))

	return next
}

// TestTriggerThatGetsFree checks the trigger of an EVSE that an event from
// before the status Pending seemed to answer. The station needed no trigger
// for that event, and the event left out its EVSE (E01.FR.16). When its
// transaction names another EVSE, the event was not the answer: the trigger
// is free, also for an event that came in between. So the CSMS asked for two
// events, and not for a third one.
func TestTriggerThatGetsFree(t *testing.T) {
	const (
		event    = "TransactionEvent"
		code     = "SecurityError"
		onSecond = `,"evse":{"id":2,"connectorId":1}`
		refuse   = "The CSMS SHALL respond with RPC Framework: " +
			"CALLERROR: SecurityError."
		asked = "a message triggered by one of the following messages: " +
			"TriggerMessageRequest, GetBaseReportRequest, " +
			"GetReportRequest."
	)

	var rules []rule

	for _, version := range []string{ocpp201, ocpp21} {
		rules = append(rules, rule{
			version: version, text: asked,
			source: "B02.FR.09, event of the second EVSE after an " +
				"event in between",
			check: func(p *probe) {
				sendsBetween(p).result(event, eventOf("zero", "2", onSecond))
			},
			fault: fault{receive: refuseAnswer},
		}, rule{
			version: version, text: refuse,
			source: "B02.FR.09, third event for two triggers, one of " +
				"them from before the reboot",
			check: func(p *probe) {
				one := sendsBetween(p)
				one.result(event, eventOf("zero", "2", onSecond))
				one.refused(event, eventOf("three", "1", ""), code)
			},
			fault: replace(code, "GenericError"),
		})
	}

	prove(t, rules...)
}

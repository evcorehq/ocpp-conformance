//go:build e2e

package strict_test

import "testing"

// rebootsWith connects an accepted station, which sends a
// TransactionEventRequest with each payload in sent. Then the station reboots
// and gets Pending.
func rebootsWith(p *probe, sent ...string) *station {
	one := accepted(p)

	for _, payload := range sent {
		one.result("TransactionEvent", payload)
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

// TestTransactionOnKnownEVSE checks that a pending station cannot answer the
// trigger for one EVSE with an event of a transaction on another EVSE. The
// event leaves out the EVSE, as E01.FR.16 allows after the first event. But
// the CSMS knows the EVSE from the event that it got before the reboot.
func TestTransactionOnKnownEVSE(t *testing.T) {
	const (
		third    = "3"
		event    = "TransactionEvent"
		code     = "SecurityError"
		onThird  = `,"evse":{"id":3,"connectorId":1}`
		onFourth = `,"evse":{"id":4,"connectorId":1}`
		refuse   = "The CSMS SHALL respond with RPC Framework: " +
			"CALLERROR: SecurityError."
		asked = "a message triggered by one of the following messages: " +
			"TriggerMessageRequest, GetBaseReportRequest, " +
			"GetReportRequest."
	)

	// other makes a transaction on EVSE 4 send an event for the trigger of
	// EVSE 3. It gets SecurityError.
	other := func(p *probe) *station {
		one := rebootsWith(p, eventBefore("Started", "0", onFourth))
		asksForEventOf(p, one, third)
		one.refused(event, eventBefore("Updated", "1", ""), code)

		return one
	}

	var rules []rule

	for _, version := range []string{ocpp201, ocpp21} {
		rules = append(rules, rule{
			version: version, text: refuse,
			source: "B02.FR.09, event of a transaction that the CSMS " +
				"knows on another EVSE",
			check: func(p *probe) { other(p) },
			fault: replace(code, "GenericError"),
		}, rule{
			version: version, text: asked,
			source: "B02.FR.09, event of the EVSE of the trigger after " +
				"a refused event",
			check: func(p *probe) {
				other(p).result(event, eventOf("two", "1", onThird))
			},
			fault: fault{receive: refuseAnswer},
		})
	}

	prove(t, rules...)
}

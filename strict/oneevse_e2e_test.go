//go:build e2e

package strict_test

import "testing"

// asksForEventOf makes the station accept a trigger for the
// TransactionEventRequest of one EVSE.
func asksForEventOf(p *probe, one *station, evse string) {
	done := one.command("TriggerMessage",
		`{"requestedMessage":"TransactionEvent","evse":{"id":`+evse+`}}`)
	one.answer(one.want("TriggerMessage"), statusAccepted)

	// The engine has read the answer before the next message.
	err := <-done
	if err != nil {
		p.fatalf("command: %v", err)
	}
}

// pending boots a station that gets Pending.
func pending(p *probe) *station {
	one := connect(p, "pending")
	if got := one.boot(); got != "Pending" {
		p.fatalf("boot: got status %s, want Pending", got)
	}

	return one
}

// TestTransactionOnOneEVSE checks that a pending station cannot answer the
// triggers for two EVSEs with events of one transaction. A transaction is on
// one EVSE, and only its first event after the EV connected must name it
// (E01.FR.16). So the CSMS asked for one event of that transaction, and for one
// of the transaction on the other EVSE.
func TestTransactionOnOneEVSE(t *testing.T) {
	const (
		first, second = "1", "2"
		event         = "TransactionEvent"
		code          = "SecurityError"
		onSecond      = `,"evse":{"id":2,"connectorId":1}`
		refuse        = "The CSMS SHALL respond with RPC Framework: " +
			"CALLERROR: SecurityError."
		asked = "a message triggered by one of the following messages: " +
			"TriggerMessageRequest, GetBaseReportRequest, " +
			"GetReportRequest."
	)

	// twice sends two events of one transaction for the triggers of two
	// EVSEs. The second one gets SecurityError.
	twice := func(p *probe) *station {
		one := pending(p)
		asksForEventOf(p, one, first)
		asksForEventOf(p, one, second)
		one.result(event, eventOf("one", "1", ""))
		one.refused(event, eventOf("one", "2", ""), code)

		return one
	}

	var rules []rule

	for _, version := range []string{ocpp201, ocpp21} {
		rules = append(rules, rule{
			version: version, text: refuse,
			source: "B02.FR.09, two events of one transaction, " +
				"triggers for two EVSEs",
			check: func(p *probe) { twice(p) },
			fault: replace(code, "GenericError"),
		}, rule{
			version: version, text: refuse,
			source: "B02.FR.09, event of a transaction that answered " +
				"the trigger of another EVSE",
			check: func(p *probe) {
				one := pending(p)
				asksForEventOf(p, one, first)
				one.result(event, eventOf("one", "1", ""))
				asksForEventOf(p, one, second)
				one.refused(event, eventOf("one", "2", onSecond), code)
			},
			fault: replace(code, "GenericError"),
		}, rule{
			version: version, text: asked,
			source: "B02.FR.09, event of the other EVSE after a " +
				"refused event",
			check: func(p *probe) {
				twice(p).result(event, eventOf("two", "1", onSecond))
			},
			fault: fault{receive: refuseAnswer},
		})
	}

	prove(t, rules...)
}

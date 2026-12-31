//go:build e2e

package strict_test

import "testing"

// triggered boots a station that gets Pending, and lets the CSMS ask for a
// Heartbeat. The station answers the command with the status.
func triggered(p *probe, status string) *station {
	one, _ := triggeredWith(p, `{"status":"`+status+`"}`)

	return one
}

// triggeredWith is triggered with the whole answer of the station. It also
// returns the request that the station answered.
func triggeredWith(p *probe, answer string) (*station, frame) {
	one := connect(p, "pending")

	if got := one.boot(); got != "Pending" {
		p.fatalf("boot: got status %s, want Pending", got)
	}

	one.command("TriggerMessage", `{"requestedMessage":"Heartbeat"}`)

	request := one.want("TriggerMessage")
	if request.action != "TriggerMessage" {
		p.fatalf("got %s, want a TriggerMessage", request.text)
	}

	one.answer(request, answer)

	return one, request
}

// triggeredIsAnswered sends the message that the CSMS asked for.
func triggeredIsAnswered(p *probe) {
	triggered(p, "Accepted").result("Heartbeat", "{}")
}

// notTriggeredIsRefused sends another message than the CSMS asked for.
func notTriggeredIsRefused(p *probe) {
	triggered(p, "Accepted").refused("StatusNotification", available(p), securityError)
}

// refusedTriggerIsNoTrigger sends the message after the station said that it
// would not.
func refusedTriggerIsNoTrigger(p *probe) {
	triggered(p, "Rejected").refused("Heartbeat", "{}", securityError)
}

// triggerCountsOnce sends the message that the CSMS asked for, and then again.
func triggerCountsOnce(p *probe) {
	one := triggered(p, "Accepted")
	one.result("Heartbeat", "{}")
	one.refused("Heartbeat", "{}", securityError)
}

// invalidAnswerIsNoTrigger sends the message after an answer that the schema
// does not allow. The station then never said that it accepts the trigger.
func invalidAnswerIsNoTrigger(answer string) func(*probe) {
	return func(p *probe) {
		one, request := triggeredWith(p, answer)

		// OCPP 2.1 tells the station that its answer is wrong.
		if p.version == ocpp21 {
			got := one.want("CALLRESULTERROR")
			if got.kind != resultErrorType || got.id != request.id {
				p.fatalf("got %s, want the CALLRESULTERROR of %s",
					got.text, request.id)
			}
		}

		one.refused("Heartbeat", "{}", securityError)
	}
}

// TestTriggerWhilePending checks which messages of a pending station get an
// answer.
func TestTriggerWhilePending(t *testing.T) {
	const (
		answer = "a message triggered by one of the following messages: " +
			"TriggerMessageRequest, GetBaseReportRequest, GetReportRequest."
		refuse = "The CSMS SHALL respond with RPC Framework: CALLERROR: " +
			"SecurityError."
		answer16 = "The Charge Point SHALL NOT send request messages to the " +
			"Central System unless it has been instructed by the Central " +
			"System to do so with a TriggerMessage.req request."
		refuse16 = "the Central System is RECOMMENDED to respond with and " +
			"RPC CallError: SecurityError."
	)

	refused := fault{receive: refuseAnswer}
	wrong := replace(securityError, "GenericError")

	var rules []rule

	for _, version := range []string{ocpp16, ocpp201, ocpp21} {
		source, yes, no := "B02.FR.09", answer, refuse
		if version == ocpp16 {
			source, yes, no = "section 4.2 and OCPP-J errata 3.8",
				answer16, refuse16
		}

		rules = append(rules, rule{
			version: version, source: source + ", triggered", text: yes,
			check: triggeredIsAnswered, fault: refused,
		}, rule{
			version: version, source: source + ", another message", text: no,
			check: notTriggeredIsRefused, fault: wrong,
		}, rule{
			version: version, source: source + ", refused trigger", text: no,
			check: refusedTriggerIsNoTrigger, fault: wrong,
		}, rule{
			version: version, source: source + ", second message", text: no,
			check: triggerCountsOnce, fault: wrong,
		}, rule{
			version: version, source: source + ", answer without status",
			text:  no,
			check: invalidAnswerIsNoTrigger(`{"STATUS":"Accepted"}`),
			fault: wrong,
		}, rule{
			version: version, source: source + ", answer with unknown field",
			text:  no,
			check: invalidAnswerIsNoTrigger(`{"status":"Accepted","foo":1}`),
			fault: wrong,
		})
	}

	for _, version := range []string{ocpp201, ocpp21} {
		rules = append(rules, rule{
			version: version, source: "B02.FR.09, report", text: answer,
			check: reportIsAnswered, fault: refused,
		})
	}

	prove(t, rules...)
}

// reportIsAnswered sends the report that the CSMS asked a pending station for.
func reportIsAnswered(p *probe) {
	one := connect(p, "pending")
	one.boot()
	one.command("GetBaseReport", `{"requestId":7,"reportBase":"FullInventory"}`)
	one.answer(one.want("GetBaseReport"), statusAccepted)
	one.result("NotifyReport",
		`{"requestId":7,"seqNo":0,"generatedAt":"`+now()+`"}`)
}

// TestNoCallBeforeAccepted16 checks the answer to a Charge Point of OCPP 1.6
// that is not accepted.
func TestNoCallBeforeAccepted16(t *testing.T) {
	const text = "When a Central System receives CALL messages (other then " +
		"BootNotification) from a Charge Point before the Charge Point is " +
		"accepted, the Central System is RECOMMENDED to respond with and " +
		"RPC CallError: SecurityError."

	wrong := replace(securityError, "GenericError")

	prove(t, rule{
		version: ocpp16, source: "OCPP-J errata 3.8, Pending", text: text,
		check: refusedUntilAccepted("pending", "Pending"), fault: wrong,
	}, rule{
		version: ocpp16, source: "OCPP-J errata 3.8, Rejected", text: text,
		check: refusedUntilAccepted("rejected", "Rejected"), fault: wrong,
	})
}

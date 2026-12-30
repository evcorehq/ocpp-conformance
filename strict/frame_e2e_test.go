//go:build e2e

package strict_test

import (
	"regexp"
	"strings"
	"testing"
)

// answersWithTheSameID checks the id of an answer.
func answersWithTheSameID(p *probe) {
	one := accepted(p)

	id, got := one.call("Heartbeat", "{}")
	if got.kind != resultType || got.id != id {
		p.fatalf("answer to %s: got %s, want the same message id", id, got.text)
	}
}

// resultID finds the message id of a CALLRESULT.
var resultID = regexp.MustCompile(`^\[3,"[^"]*"`)

// otherID answers a Heartbeat with an id that no CALL has. The answer to the
// boot, the one with an interval, keeps its id.
var otherID = fault{receive: func(text string) []string {
	if !strings.Contains(text, `"interval"`) {
		text = resultID.ReplaceAllString(text, `[3,"nobody"`)
	}

	return []string{text}
}}

// TestAnswerHasIDOfCall checks which CALL an answer belongs to.
func TestAnswerHasIDOfCall(t *testing.T) {
	const text = "This MUST be the exact same ID that is in the call " +
		"request so that the recipient can match request and result."

	prove(t, rule{
		version: ocpp16, source: "OCPP-J section 4.1.4",
		text: "A message ID for a CALLRESULT or CALLERROR message MUST be " +
			"equal to that of the CALL message that the CALLRESULT or " +
			"CALLERROR message is a response to.",
		check: answersWithTheSameID, fault: otherID,
	}, rule{
		version: ocpp201, source: "Part 4 section 4.2.2", text: text,
		check: answersWithTheSameID, fault: otherID,
	}, rule{
		version: ocpp21, source: "Part 4 section 4.2.2", text: text,
		check: answersWithTheSameID, fault: otherID,
	})
}

// sendsOneCallAtATime asks for two commands at once and holds the answer to
// the first one back.
func sendsOneCallAtATime(p *probe) {
	one := accepted(p)
	commands := []<-chan error{
		one.command("ClearCache", "{}"), one.command("ClearCache", "{}"),
	}

	first := one.want("first CALL")
	one.quiet("the CALL " + first.id + " has no answer yet")
	one.answer(first, statusAccepted)

	second := one.want("second CALL")
	one.answer(second, statusAccepted)

	for _, done := range commands {
		err := <-done
		if err != nil {
			p.fatalf("command: %v", err)
		}
	}
}

// TestOneCallAtATime checks that a CALL waits for the answer to the one
// before.
func TestOneCallAtATime(t *testing.T) {
	const text = "A Charging Station or CSMS SHALL NOT send a CALL message " +
		"to the other party unless the CALL message it sent before has " +
		"been responded to or has timed out."

	early := inject("ClearCache", `[2,"early","ClearCache",{}]`)

	prove(t, rule{
		version: ocpp16, source: "OCPP-J section 4.1.1",
		text: "A Charge Point or Central System SHOULD NOT send a CALL " +
			"message to the other party unless all the CALL messages it " +
			"sent before have been responded to or have timed out.",
		check: sendsOneCallAtATime, fault: early,
	}, rule{
		version: ocpp201, source: "Part 4 section 4.1.1", text: text,
		check: sendsOneCallAtATime, fault: early,
	}, rule{
		version: ocpp21, source: "Part 4 section 4.1.1", text: text,
		check: sendsOneCallAtATime, fault: early,
	})
}

// TestNoAnswerToSend checks that a SEND message gets no answer.
func TestNoAnswerToSend(t *testing.T) {
	prove(t, rule{
		version: ocpp21, source: "Part 4 section 4.2.4",
		text: "The receiver SHALL NOT respond to a SEND message with a " +
			"CALLRESULT or CALLERROR message.",
		check: func(p *probe) {
			one := accepted(p)
			one.send(`[6,"send-1","NotifyPeriodicEventStream",{"id":1,` +
				`"pending":0,"basetime":"` + now() +
				`","data":[{"t":0,"v":"1"}]}]`)
			one.quiet("a SEND message gets no answer")
			one.result("Heartbeat", "{}")
		},
		fault: fault{reply: func(sent string) string {
			if sent[1] == '6' {
				return `[3,"send-1",{}]`
			}

			return ""
		}},
	})
}

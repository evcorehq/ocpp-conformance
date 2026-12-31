//go:build e2e

package strict_test

import (
	"fmt"
	"strings"
	"testing"
)

// TestWrongAnswerIsCallResultError checks what the engine does with a
// CALLRESULT that the schema does not allow.
func TestWrongAnswerIsCallResultError(t *testing.T) {
	prove(t, rule{
		version: ocpp21, source: "FR.06",
		text: "The Charging Station/CSMS SHALL respond with a RPC " +
			"Framework: CALLRESULTERROR.",
		check: func(p *probe) {
			one := accepted(p)
			one.command("ClearCache", "{}")

			request := one.want("ClearCache")
			one.answer(request, `{"status":"Nonsense"}`)

			got := one.want("CALLRESULTERROR")
			if got.kind != resultErrorType || got.id != request.id {
				p.fatalf("got %s, want the CALLRESULTERROR of %s",
					got.text, request.id)
			}
		},
		fault: replace(`[5,`, `[4,`),
	})
}

// TestSendAtAnyTime sends many SEND messages while a CALL waits for the CSMS.
func TestSendAtAnyTime(t *testing.T) {
	const many = 100

	prove(t, rule{
		version: ocpp21, source: "Part 4 section 4.2.4, any time",
		text: "The sender MAY send a SEND message at any time, i.e. there is " +
			"no need to wait for the CALLRESULT of the previous CALL message " +
			"before sending it.",
		check: func(p *probe) {
			one := accepted(p)
			release := one.hold()
			one.send(`[2,"held","TransactionEvent",` + event(heldToken) + `]`)

			for number := range many {
				one.send(fmt.Sprintf(
					`[6,"stream-%d","NotifyPeriodicEventStream",{"id":1,`+
						`"pending":0,"basetime":"%s",`+
						`"data":[{"t":0,"v":"1"}]}]`, number, now()))
			}

			release()

			got := one.want("answer to the CALL before the SEND messages")
			if got.kind != resultType || got.id != "held" {
				p.fatalf("got %s, want the CALLRESULT of held", got.text)
			}

			// Nothing else came, and the connection is still open.
			one.result("Heartbeat", "{}")
		},
		fault: fault{reply: func(sent string) string {
			if strings.HasPrefix(sent, `[6,"stream-99"`) {
				return `[4,"stream-99","GenericError","",{}]`
			}

			return ""
		}},
	})
}

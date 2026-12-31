//go:build e2e

package strict_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// clockError is how far the time of the engine may be from the time of
// the test. Both read the clock of the same computer.
const clockError = 5 * time.Second

// answers checks that a CALL gets a CALLRESULT.
func answers(action, payload string) func(*probe) {
	return func(p *probe) { accepted(p).result(action, payload) }
}

// answersEmpty checks that a CALL gets a CALLRESULT with no field.
func answersEmpty(action, payload string) func(*probe) {
	return func(p *probe) {
		got := accepted(p).result(action, payload)
		if string(got) != "{}" {
			p.fatalf("got %s, want {}", got)
		}
	}
}

// tellsTime checks the time in the answer to a Heartbeat.
func tellsTime(p *probe) {
	got := decode[struct {
		CurrentTime time.Time `json:"currentTime"`
	}](p, accepted(p).result("Heartbeat", "{}"))

	if away := time.Since(got.CurrentTime).Abs(); away > clockError {
		p.fatalf("currentTime %v is %v away", got.CurrentTime, away)
	}
}

// TestHeartbeatTellsTime checks the answer to a Heartbeat.
func TestHeartbeatTellsTime(t *testing.T) {
	const text = "The HeartbeatResponse message SHALL contain the current " +
		"time of the CSMS."

	wrong := replace(`"currentTime":"20`, `"currentTime":"19`)

	prove(t, rule{
		version: ocpp16, source: "section 4.6",
		text: "The response PDU SHALL contain the current time of the " +
			"Central System",
		check: tellsTime, fault: wrong,
	}, rule{
		version: ocpp201, source: "G02.FR.03", text: text,
		check: tellsTime, fault: wrong,
	}, rule{
		version: ocpp21, source: "G02.FR.03", text: text,
		check: tellsTime, fault: wrong,
	})
}

// TestNotificationsGetAnswer checks that each notification gets its answer.
func TestNotificationsGetAnswer(t *testing.T) {
	const (
		security = "The CSMS SHALL confirm the receipt of the notification " +
			"using the SecurityEventNotificationResponse message."
		meter = "When CSMS receives a MeterValuesRequest | CSMS SHALL " +
			"respond with MeterValuesResponse."
	)

	securityEvent := answers("SecurityEventNotification",
		`{"type":"StartupOfTheDevice","timestamp":"`+now()+`"}`)
	meterValues := answers("MeterValues", `{"evseId":1,"meterValue":[{`+
		`"timestamp":"`+now()+`","sampledValue":[{"value":1}]}]}`)
	wrong := fault{receive: refuseAnswer}

	prove(t, rule{
		version: ocpp16, source: "section 4.7",
		text: "Upon receipt of a MeterValues.req PDU, the Central System " +
			"SHALL respond with a MeterValues.conf.",
		check: answers("MeterValues", `{"connectorId":1,"meterValue":[{`+
			`"timestamp":"`+now()+`","sampledValue":[{"value":"1"}]}]}`),
		fault: wrong,
	}, rule{
		version: ocpp16, source: "section 4.9",
		text: "Upon receipt of a StatusNotification.req PDU, the Central " +
			"System SHALL respond with a StatusNotification.conf PDU.",
		check: answers("StatusNotification",
			`{"connectorId":1,"errorCode":"NoError","status":"Available"}`),
		fault: wrong,
	}, rule{
		version: ocpp16, source: "Security Whitepaper A04.FR.03",
		text: "The Central System SHALL confirm the receipt of the " +
			"notification using the SecurityEventNotification.conf message.",
		check: securityEvent, fault: wrong,
	}, rule{
		version: ocpp201, source: "A04.FR.03", text: security,
		check: securityEvent, fault: wrong,
	}, rule{
		version: ocpp201, source: "J01.FR.18", text: meter,
		check: meterValues, fault: wrong,
	}, rule{
		version: ocpp21, source: "A04.FR.03", text: security,
		check: securityEvent, fault: wrong,
	}, rule{
		version: ocpp21, source: "J01.FR.18", text: meter,
		check: meterValues, fault: wrong,
	})
}

// TestNotifyEventGetsEmptyAnswer checks the answer to a NotifyEvent.
func TestNotifyEventGetsEmptyAnswer(t *testing.T) {
	const text = "The CSMS SHALL respond with an empty NotifyEventResponse."

	check := answersEmpty("NotifyEvent", `{"generatedAt":"`+now()+`",`+
		`"seqNo":0,"eventData":[{"eventId":1,"timestamp":"`+now()+`",`+
		`"trigger":"Delta","actualValue":"Available",`+
		`"eventNotificationType":"HardWiredNotification",`+
		`"component":{"name":"Connector"},`+
		`"variable":{"name":"AvailabilityState"}}]}`)
	wrong := replace(`{}`, `{"status":"Accepted"}`)

	prove(t, rule{
		version: ocpp201, source: "N07.FR.03", text: text,
		check: check, fault: wrong,
	}, rule{
		version: ocpp21, source: "N07.FR.03", text: text,
		check: check, fault: wrong,
	})
}

// TestUnknownVendor checks the answer to a DataTransfer of a vendor that
// nobody knows. The enumeration (section 7.23) has the name UnknownVendorId.
func TestUnknownVendor(t *testing.T) {
	const text = "If the recipient of the request has no implementation for " +
		"the specific vendorId it SHALL return a status ‘UnknownVendor’ and " +
		"the data element SHALL not be present."

	prove(t, rule{
		version: ocpp16, source: "section 4.3", text: text,
		check: func(p *probe) {
			answer := accepted(p).result("DataTransfer",
				`{"vendorId":"com.example.nobody","data":"x"}`)
			got := decode[map[string]json.RawMessage](p, answer)

			_, data := got["data"]
			if string(got["status"]) != `"UnknownVendorId"` || data {
				p.fatalf("got %s, want UnknownVendorId and no data", answer)
			}
		},
		fault: replace("UnknownVendorId", "Accepted"),
	}, rule{
		version: ocpp16, source: "section 4.3, data of the CSMS", text: text,
		check: func(p *probe) {
			_, got := accepted(p).call("DataTransfer",
				`{"vendorId":"`+wrongVendor+`"}`)
			if strings.Contains(got.text, `"data"`) {
				p.fatalf("got %s, want no data", got.text)
			}
		},
		fault: fault{receive: func(text string) []string {
			return []string{strings.Replace(text, "{}", `{"data":"x"}`, 1)}
		}},
	})
}

// TestRepeatedHeartbeatTellsTime sends one Heartbeat twice, as a station does
// that lost the first answer.
func TestRepeatedHeartbeatTellsTime(t *testing.T) {
	const (
		text = "The HeartbeatResponse message SHALL contain the current " +
			"time of the CSMS."
		pause = 2 * time.Second
	)

	check := func(p *probe) {
		one := accepted(p)

		var times [2]time.Time

		for index := range times {
			one.send(`[2,"again","Heartbeat",{}]`)

			times[index] = decode[struct{ CurrentTime time.Time }](
				p, one.want("answer to Heartbeat").payload,
			).CurrentTime

			if away := time.Since(times[index]).Abs(); away > clockError {
				p.fatalf("the time of answer %d is %v away", index+1, away)
			}

			time.Sleep(pause)
		}

		if later := times[1].Sub(times[0]); later < pause/2 {
			p.fatalf("the second answer is only %v later", later)
		}
	}

	// A CSMS that keeps its first answer and sends it again.
	stale := func() fault {
		var first string

		return fault{receive: func(text string) []string {
			if strings.HasPrefix(text, `[3,"again"`) {
				if first == "" {
					first = text
				}

				text = first
			}

			return []string{text}
		}}
	}

	prove(t, rule{
		version: ocpp201, source: "G02.FR.03, repeated", text: text,
		check: check, fault: stale(),
	}, rule{
		version: ocpp21, source: "G02.FR.03, repeated", text: text,
		check: check, fault: stale(),
	})
}

//go:build e2e

package strict_test

import (
	"fmt"
	"testing"
)

// started is the answer to a StartTransaction of OCPP 1.6.
type started struct {
	TransactionID *int `json:"transactionId"`
	IDTagInfo     struct {
		Status string `json:"status"`
	} `json:"idTagInfo"`
}

// start sends a StartTransaction with the identifier.
func start(p *probe, token string) started {
	return decode[started](p, accepted(p).result("StartTransaction",
		`{"connectorId":1,"idTag":"`+token+`","meterStart":0,`+
			`"timestamp":"`+now()+`"}`))
}

// TestStartTransaction checks the answer to a StartTransaction.
func TestStartTransaction(t *testing.T) {
	prove(t, rule{
		version: ocpp16, source: "section 4.8, content",
		text: "This response PDU MUST include a transaction id and an " +
			"authorization status value.",
		check: func(p *probe) {
			got := start(p, goodToken)
			if got.TransactionID == nil || got.IDTagInfo.Status != "Accepted" {
				p.fatalf("got %+v, want a transactionId and Accepted", got)
			}
		},
		fault: replace(`"transactionId"`, `"id"`),
	}, rule{
		version: ocpp16, source: "section 4.8, identifier",
		text: "The Central System MUST verify validity of the identifier in " +
			"the StartTransaction.req PDU, because the identifier might have " +
			"been authorized locally by the Charge Point using outdated " +
			"information.",
		check: func(p *probe) {
			if got := start(p, blockedToken).IDTagInfo.Status; got != "Blocked" {
				p.fatalf("got status %s for a blocked identifier", got)
			}
		},
		fault: replace("Blocked", "Accepted"),
	})
}

// TestStopOfLostTransaction checks the answer to a transaction whose id never
// reached the Charge Point.
func TestStopOfLostTransaction(t *testing.T) {
	prove(t, rule{
		version: ocpp16, source: "section 4.8, transactionId -1",
		text: "The Central System SHALL respond as if these messages refer " +
			"to a valid transactionId, so that the Charge Point is not " +
			"blocked by this.",
		check: func(p *probe) {
			accepted(p).result("StopTransaction",
				`{"transactionId":-1,"meterStop":10,"timestamp":"`+now()+`"}`)
		},
		fault: fault{receive: refuseAnswer},
	}, rule{
		version: ocpp16, source: "section 4.8, MeterValues of -1",
		text: "The Central System SHALL respond as if these messages refer " +
			"to a valid transactionId, so that the Charge Point is not " +
			"blocked by this.",
		check: answers("MeterValues", `{"connectorId":1,"transactionId":-1,`+
			`"meterValue":[{"timestamp":"`+now()+
			`","sampledValue":[{"value":"1"}]}]}`),
		fault: fault{receive: refuseAnswer},
	})
}

// event is the payload of a TransactionEvent that starts a transaction.
func event(token string) string {
	return fmt.Sprintf(`{"eventType":"Started","timestamp":"%s",`+
		`"triggerReason":"Authorized","seqNo":0,`+
		`"transactionInfo":{"transactionId":"%s"},`+
		`"evse":{"id":1,"connectorId":1},`+
		`"idToken":{"idToken":"%s","type":"Central"}}`,
		now(), identity("transaction"), token)
}

// tellsStatus checks the authorization status of an identifier.
func tellsStatus(token, want string) func(*probe) {
	return func(p *probe) {
		got := decode[struct {
			IDTokenInfo struct {
				Status string `json:"status"`
			} `json:"idTokenInfo"`
		}](p, accepted(p).result("TransactionEvent", event(token)))

		if got.IDTokenInfo.Status != want {
			p.fatalf("got status %q for %s, want %s",
				got.IDTokenInfo.Status, token, want)
		}
	}
}

// TestTransactionEvent checks the answer to a TransactionEvent.
func TestTransactionEvent(t *testing.T) {
	const (
		validity = "The CSMS SHALL verify the validity of the identifier " +
			"in TransactionEventRequest."
		status = "The CSMS SHALL send a TransactionEventResponse that " +
			"includes in idTokenInfo an authorization status value"
	)

	good, blocked := tellsStatus(goodToken, "Accepted"),
		tellsStatus(blockedToken, "Blocked")

	prove(t, rule{
		version: ocpp201, source: "E01.FR.11", text: validity,
		check: blocked, fault: replace("Blocked", "Accepted"),
	}, rule{
		version: ocpp201, source: "E01.FR.12", text: status,
		check: good, fault: replace(`"idTokenInfo"`, `"info"`),
	}, rule{
		version: ocpp21, source: "E01.FR.11", text: validity,
		check: blocked, fault: replace("Blocked", "Accepted"),
	}, rule{
		version: ocpp21, source: "E01.FR.12", text: status,
		check: good, fault: replace(`"idTokenInfo"`, `"info"`),
	})
}

// everyEventIsAnswered sends the three events of one transaction.
func everyEventIsAnswered(p *probe) {
	one := accepted(p)
	id := identity("transaction")

	for number, kind := range []string{"Started", "Updated", "Ended"} {
		one.result("TransactionEvent", fmt.Sprintf(
			`{"eventType":"%s","timestamp":"%s","triggerReason":"Trigger",`+
				`"seqNo":%d,"transactionInfo":{"transactionId":"%s"}}`,
			kind, now(), number, id))
	}
}

// TestEveryTransactionEventGetsAnswer checks the answer to each eventType.
func TestEveryTransactionEventGetsAnswer(t *testing.T) {
	const text = "When CSMS receives a TransactionEventRequest | CSMS SHALL " +
		"respond with TransactionEventResponse."

	refused := fault{receive: refuseAnswer}

	prove(t, rule{
		version: ocpp201, source: "J02.FR.19", text: text,
		check: everyEventIsAnswered, fault: refused,
	}, rule{
		version: ocpp21, source: "J02.FR.19", text: text,
		check: everyEventIsAnswered, fault: refused,
	})
}

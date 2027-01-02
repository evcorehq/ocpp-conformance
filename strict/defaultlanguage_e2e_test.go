//go:build e2e

package strict_test

import (
	"strings"
	"testing"

	messages21 "github.com/evcorehq/ocppapi/ocpp21/messages"
	types21 "github.com/evcorehq/ocppapi/ocpp21/types"
)

// textIn is a text for the EV driver in the language.
func textIn(language, content string) *types21.MessageContentType {
	return &types21.MessageContentType{
		Format:   types21.MessageFormatEnumType_MESSAGE_FORMAT_ENUM_TYPE_UTF8,
		Language: &language, Content: content,
	}
}

// TestExtraLanguagesComeWithTheDefaultLanguage checks the texts of the CSMS in
// an answer to a TransactionEventRequest. The engine must not pass on other
// languages without the default language.
func TestExtraLanguagesComeWithTheDefaultLanguage(t *testing.T) {
	const (
		extra   = `"updatedPersonalMessageExtra"`
		running = `{"eventType":"Updated","timestamp":"2026-12-25T10:00:00Z",` +
			`"triggerReason":"ChargingStateChanged","seqNo":1,` +
			`"transactionInfo":{"transactionId":"language",` +
			`"chargingState":"Charging"}}`
	)

	french := []*types21.MessageContentType{textIn("fr", "0,30 EUR par kWh")}

	prove(t, rule{
		version: ocpp21, source: "I06.FR.02",
		text: "The CSMS SHALL respond with a TransactionEventResponse " +
			"message to the Charging Station, containing the updated " +
			"tariff information in the default language in the " +
			"updatedPersonalMessage field and optionally other languages " +
			"of this in updatedPersonalMessageExtra fields.",
		check: func(p *probe) {
			one := accepted(p)
			chosen.Store(one.id, &messages21.TransactionEventResponse{
				UpdatedPersonalMessage:      textIn("en", "0.30 EUR per kWh"),
				UpdatedPersonalMessageExtra: french,
			})

			both := string(one.result("TransactionEvent", running))
			if !strings.Contains(both, extra) ||
				!strings.Contains(both, `"updatedPersonalMessage"`) {
				p.fatalf("the station did not get both languages: %s", both)
			}

			chosen.Store(one.id, &messages21.TransactionEventResponse{
				UpdatedPersonalMessageExtra: french,
			})

			_, answer := one.call("TransactionEvent", running)
			if strings.Contains(answer.text, extra) {
				p.fatalf("the station got %s", answer.text)
			}
		},
		fault: fault{receive: func(text string) []string {
			empty, found := strings.CutSuffix(text, ",{}]")
			if !found {
				return []string{text}
			}

			return []string{empty + ",{" + extra + `:[{"format":"UTF8",` +
				`"language":"fr","content":"0,30 EUR par kWh"}]}]`}
		}},
	})
}

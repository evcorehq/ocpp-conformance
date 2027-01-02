//go:build e2e

package strict_test

import (
	"strings"
	"testing"
)

const (
	// inEnglish is the text in the default language, in the JSON form of
	// ocppapi and of OCPP.
	inEnglish = `"updatedPersonalMessage":{"format":%s,` +
		`"content":"0.30 EUR per kWh","language":"en"}`
	// inFrench is the same text in another language.
	inFrench = `"updatedPersonalMessageExtra":[{"format":%s,` +
		`"content":"0,30 EUR par kWh","language":"fr"}]`
)

// withFormat puts the format UTF8 in the texts, in the form that its reader
// needs.
func withFormat(format string, texts ...string) string {
	return "{" + strings.ReplaceAll(
		strings.Join(texts, ","), "%s", format,
	) + "}"
}

// TestExtraLanguagesComeWithTheDefaultLanguage checks the texts of the CSMS in
// an answer to a TransactionEventRequest. The engine must not pass on other
// languages without the default language.
func TestExtraLanguagesComeWithTheDefaultLanguage(t *testing.T) {
	const (
		// enum is UTF8 in ocppapi.
		enum  = `"MESSAGE_FORMAT_ENUM_TYPE_UTF8"`
		utf8  = `"UTF8"`
		extra = "updatedPersonalMessageExtra"
	)

	prove(t, rule{
		version: ocpp21, source: "I06.FR.02",
		text: "The CSMS SHALL respond with a TransactionEventResponse " +
			"message to the Charging Station, containing the updated " +
			"tariff information in the default language in the " +
			"updatedPersonalMessage field and optionally other languages " +
			"of this in updatedPersonalMessageExtra fields.",
		check: func(p *probe) {
			one := accepted(p)
			update := eventOf("language", "1", "")

			decided.Store(one.id, withFormat(enum, inEnglish, inFrench))

			both := string(one.result("TransactionEvent", update))
			if !strings.Contains(both, extra) ||
				!strings.Contains(both, `"updatedPersonalMessage":`) {
				p.fatalf("the station got not both languages: %s", both)
			}

			decided.Store(one.id, withFormat(enum, inFrench))

			_, answer := one.call("TransactionEvent", update)
			if strings.Contains(answer.text, extra) {
				p.fatalf("the station got %s", answer.text)
			}
		},
		fault: fault{receive: func(text string) []string {
			if !strings.HasPrefix(text, "[3,") || !strings.HasSuffix(
				text, ",{}]",
			) {
				return []string{text}
			}

			return []string{strings.TrimSuffix(text, "{}]") +
				withFormat(utf8, inFrench) + "]"}
		}},
	})
}

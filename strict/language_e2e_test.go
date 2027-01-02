//go:build e2e

package strict_test

import "testing"

// TestOnlyLanguageTagsAreSent checks the requests with a language. It gives the
// engine "en-US", which must arrive, and then a text that is no language tag,
// such as the "en_US" of many programs, which must not.
func TestOnlyLanguageTagsAreSent(t *testing.T) {
	const (
		display = `{"message":{"id":1,"priority":"AlwaysFront","message":{` +
			`"format":"UTF8","content":"Hi","language":"`
		list = `{"versionNumber":1,"updateType":"Full",` +
			`"localAuthorizationList":[{"idToken":{"idToken":"A",` +
			`"type":"Central"},"idTokenInfo":{"status":"Accepted",`
		shown  = "SetDisplayMessage"
		listed = "SendLocalList"
	)

	var rules []rule

	for _, version := range releases2x() {
		for name, language := range map[string]string{
			"underscore": "en_US", "no letters": "!!", "empty": "",
		} {
			for _, one := range []struct {
				source, text string
				command      forbidden
			}{
				{
					"O01.FR.17, " + name, `Language SHALL be specified as ` +
						`RFC-5646 tags, see: [RFC5646], example: US English ` +
						`is: "en-US"`,
					inLanguage(shown, display, language, `"}}}`),
				},
				{
					"C01.FR.17, language1, " + name, `Language SHALL be ` +
						`specified as RFC-4646 tags, see: [RFC5646], ` +
						`example: US English is: "en-US".`,
					inLanguage(listed, list+`"language1":"`, language, `"}}]}`),
				},
				{
					"C01.FR.17, personalMessage, " + name, `Language SHALL ` +
						`be specified as RFC-4646 tags, see: [RFC5646], ` +
						`example: US English is: "en-US".`,
					inLanguage(listed, list+`"personalMessage":{`+
						`"format":"UTF8","content":"Hi","language":"`,
						language, `"}}}]}`),
				},
			} {
				rules = append(rules, rule{
					version: version, source: one.source, text: one.text,
					check: neverSent(one.command), fault: sendsIt(one.command),
				})
			}
		}
	}

	prove(t, rules...)
}

// inLanguage is a command with "en-US" between open and end, and the same
// command with another text in its place.
func inLanguage(command, open, language, end string) forbidden {
	const english = "en-US"

	return forbidden{
		command: command, action: command, answer: statusAccepted,
		allowed: open + english + end, payload: open + language + end,
		holds: english,
	}
}

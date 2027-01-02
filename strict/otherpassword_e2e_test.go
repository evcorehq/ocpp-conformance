//go:build e2e

package strict_test

import "testing"

// instancePassword is a Variable with the name of the password, in a Component
// with an instance. It is not the password of the Charging Station: that one
// is SecurityCtrlr.BasicAuthPassword, without an instance (A01).
const instancePassword = `"component":{"name":"SecurityCtrlr",` +
	`"instance":"other"},"variable":{"name":"BasicAuthPassword"}`

// takesOwnPassword is the rule for one order of the password of the station
// and the other Variable, in one request. The station had ownPassword, and
// accepts both values. It then connects with nextOwnPassword only.
func takesOwnPassword(version, place string, changes ...change) rule {
	const second = 2

	return rule{
		version: version,
		source: "A01.FR.03, another Variable named BasicAuthPassword " +
			place,
		text: "The CSMS SHALL assume that the authorization key change " +
			"was successful, and no longer accept the credentials " +
			"previously used by the Charging Station.",
		check: func(p *probe) {
			id := identity("accepted")
			registerWith(p, id, `"securityProfile":1,`+
				`"basicAuthPassword":"`+ownPassword+`"`)

			older := door{password: ownPassword}

			one, code, err := dialAt(p, id, p.version, older)
			if err != nil {
				p.fatalf("connect: HTTP %d: %v", code, err)
			}

			one.boot()
			setsAll(one, changes...)

			_, code, err = dialAt(p, id, p.version, older)
			if err == nil {
				p.fatalf("the engine takes the old password: HTTP %d", code)
			}

			_, code, err = dialAt(
				p, id, p.version, door{password: nextOwnPassword},
			)
			if err != nil {
				p.fatalf("connect with the new password: HTTP %d: %v",
					code, err)
			}
		},
		// A CSMS that still takes the old password.
		fault: fault{door: func(_ *probe, number int, at door) door {
			if number < second {
				return at
			}

			return door{password: nextOwnPassword}
		}},
	}
}

// TestPasswordNextToAnotherVariable checks which password the engine takes
// when one request sets the password of the station and another Variable with
// the same name. The station accepts both. Its password is then the new one,
// wherever the other Variable is in the request.
func TestPasswordNextToAnotherVariable(t *testing.T) {
	other := change{instancePassword, "not-the-password-0000", "Accepted"}
	own := change{ownVariable, nextOwnPassword, "Accepted"}

	var rules []rule

	for _, version := range []string{ocpp201, ocpp21} {
		rules = append(rules,
			takesOwnPassword(version, "before", other, own),
			takesOwnPassword(version, "after", own, other),
		)
	}

	prove(t, rules...)
}

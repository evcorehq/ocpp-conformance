//go:build e2e

package strict_test

import "testing"

// named is a command that gives a station a name to connect with: its own
// identity, or the cellular network that it prefers.
type named struct {
	versions     []string
	source, text string
	action       string
	open, end    string
	answer       string
	right, wrong string
}

// TestOnlyUsableNamesAreSent gives the engine a name that a station can connect
// with, which must arrive, and then one that it can't, which must not.
func TestOnlyUsableNamesAreSent(t *testing.T) {
	var rules []rule

	for _, one := range append(identityNames(), networkNames()...) {
		command := forbidden{
			command: one.action, action: one.action, answer: one.answer,
			allowed: one.open + one.right + one.end,
			payload: one.open + one.wrong + one.end,
			holds:   one.right,
		}

		for _, version := range one.versions {
			rules = append(rules, rule{
				version: version, source: one.source, text: one.text,
				check: neverSent(command), fault: sendsIt(command),
			})
		}
	}

	prove(t, rules...)
}

// identityNames are the variables and the field with the identity of a station.
// A station that takes a forbidden one can no longer connect.
func identityNames() []named {
	const (
		variables = "SetVariables"

		open = `{"setVariableData":[`
		next = `},"variable":{"name":"Identity"}`
		data = `{"component":{"name":"SecurityCtrlr"` + next
		slot = `{"component":{"name":"NetworkConfiguration",` +
			`"instance":"1"` + next

		value  = `,"attributeValue":"`
		end    = `"}]}`
		result = `{"setVariableResult":[`
		stored = `,"attributeStatus":"Accepted"}]}`

		colon = `the colon ":" character SHALL NOT be used, because the ` +
			`unique identifier is also used for the basic authentication ` +
			`username.`
	)

	only21 := []string{ocpp21}

	return []named{
		{
			versions: releases2x(), source: "Part 4 section 3.1.1, colon",
			text: colon, action: variables, open: open + data + value, end: end,
			answer: result + data + stored, right: "RDAM|123", wrong: "RDAM:123",
		},
		{
			versions: releases2x(), source: "SecurityCtrlr, Identity",
			text: "it SHALL only contain characters that are allowed for " +
				"identifierString.",
			action: variables, open: open + data + value, end: end,
			answer: result + data + stored, right: "RDAM-123", wrong: "RDAM 123",
		},
		{
			versions: releases2x(), source: "Part 4 section 3.1.1, empty",
			text: "and then a string uniquely identifying the Charging " +
				"Station.",
			action: variables, open: open + data + value, end: end,
			answer: result + data + stored, right: "RDAM-123", wrong: "",
		},
		{
			versions: only21, source: "NetworkConfiguration, Identity",
			text: colon, action: variables, open: open + slot + value, end: end,
			answer: result + slot + stored,
			right:  "RDAM-123", wrong: "RDAM:123",
		},
		{
			versions: only21, source: "NetworkConnectionProfileType, identity",
			text: colon, action: networkProfile,
			open: profile + `"identity":"`, end: `"}}`,
			right: "RDAM-123", wrong: "RDAM:123",
		},
	}
}

// networkNames are the cellular networks that a station prefers.
func networkNames() []named {
	return []named{{
		versions: releases2x(), source: "APNType, preferredNetwork",
		text:   "Preferred network, written as MCC and MNC concatenated.",
		action: networkProfile,
		open: profile + `"apn":{"apn":"internet",` +
			`"apnAuthentication":"AUTO","preferredNetwork":"`,
		end: `"}}}`, right: "20404", wrong: "KPN",
	}}
}

// networkProfile is the Action that gives a station a network profile, and
// profile the begin of its payload.
const (
	networkProfile = "SetNetworkProfile"
	profile        = `{"configurationSlot":1,"connectionData":{` +
		`"ocppInterface":"Wireless0","ocppTransport":"JSON",` +
		`"messageTimeout":30,"ocppVersion":"OCPP20","securityProfile":2,` +
		`"ocppCsmsUrl":"wss://csms.example.com/ocpp",`
)

//go:build e2e

package strict_test

import "testing"

// The passwords of a station that has one for itself and one for a network
// profile.
const (
	ownPassword     = "password-of-the-station"
	nextOwnPassword = "next-password-of-the-station"
	slotPassword    = "password-of-the-profile"
	nextSlot        = "next-password-of-the-profile"
)

// The Variables that hold the two passwords. The profile is in slot 1. The
// station reports no NetworkConfigurationPriority with that slot, so the CSMS
// may change it (B09.FR.21).
const (
	ownVariable = `"component":{"name":"SecurityCtrlr"},` +
		`"variable":{"name":"BasicAuthPassword"}`
	slotVariable = `"component":{"name":"NetworkConfiguration",` +
		`"instance":"1"},"variable":{"name":"BasicAuthPassword"}`
)

// change is a new value of a Variable, and the status that the station answers.
type change struct{ variable, value, status string }

// setsAll sends all changes in one SetVariablesRequest, and the station answers
// each of them.
func setsAll(one *station, changes ...change) {
	data, results := "", ""

	for index, each := range changes {
		if index > 0 {
			data, results = data+",", results+","
		}

		data += `{"attributeValue":"` + each.value + `",` + each.variable + `}`
		results += `{"attributeStatus":"` + each.status + `",` +
			each.variable + `}`
	}

	done := one.command("SetVariables", `{"setVariableData":[`+data+`]}`)
	one.answer(one.want("SetVariables"), `{"setVariableResult":[`+results+`]}`)

	err := <-done
	if err != nil {
		one.probe.fatalf("command: %v", err)
	}
}

// keepsRefusedSlot gives a network profile a password, which the station
// accepts. Then the CSMS changes the password of the station and the one of the
// profile with one request. The station takes the first and refuses the second.
// So the station still has the older password of the profile.
func keepsRefusedSlot(status string) func(*probe) {
	return func(p *probe) {
		id := identity("accepted")
		registerWith(p, id, `"securityProfile":1,"basicAuthPassword":"`+
			ownPassword+`"`)

		one, code, err := dialAt(p, id, p.version, door{password: ownPassword})
		if err != nil {
			p.fatalf("connect: HTTP %d: %v", code, err)
		}

		one.boot()
		setsAll(one, change{slotVariable, slotPassword, "Accepted"})
		setsAll(one,
			change{ownVariable, nextOwnPassword, "Accepted"},
			change{slotVariable, nextSlot, status},
		)

		_, code, err = dialAt(p, id, p.version, door{password: slotPassword})
		if err != nil {
			p.fatalf("connect with the kept password: HTTP %d: %v", code, err)
		}
	}
}

// TestRefusedPasswordOfNetworkProfile checks that the answer for one password
// says nothing about the other one of the same request.
func TestRefusedPasswordOfNetworkProfile(t *testing.T) {
	const second = 2

	var rules []rule

	for _, status := range []string{"Rejected", "RebootRequired"} {
		rules = append(rules, rule{
			version: ocpp21,
			source:  "A01.FR.04, two passwords in one request, " + status,
			text: "The CSMS SHALL assume that the Charging Station has NOT " +
				"changed the password. Therefore the CSMS SHALL keep " +
				"accepting the old credentials.",
			check: keepsRefusedSlot(status),
			fault: fault{door: func(_ *probe, number int, at door) door {
				if number < second {
					return at
				}

				return door{password: "a-password-of-nobody"}
			}},
		})
	}

	prove(t, rules...)
}

// keepsNewerSlot changes the password of the station and the one of the network
// profile in use with one request. The station stores both, in that order, and
// its answer gets lost. Then it connects with the profile, with its own
// password, and with the profile again.
func keepsNewerSlot(p *probe) {
	id := identity("accepted")
	registerWith(p, id, `"securityProfile":1,"basicAuthPassword":"`+
		ownPassword+`"`)

	connect := func(password string) *station {
		one, code, err := dialAt(p, id, p.version, door{password: password})
		if err != nil {
			p.fatalf("connect with %q: HTTP %d: %v", password, code, err)
		}

		one.boot()

		return one
	}
	leave := func(one *station) { _ = one.socket.CloseNow() }

	one := connect(ownPassword)
	setsAll(one, change{slotVariable, slotPassword, "Accepted"})
	leave(one)

	one = connect(slotPassword)
	one.command("SetVariables", `{"setVariableData":[`+
		`{"attributeValue":"`+nextOwnPassword+`",`+ownVariable+`},`+
		`{"attributeValue":"`+nextSlot+`",`+slotVariable+`}]}`)
	one.want("SetVariables")
	leave(one)

	leave(connect(nextSlot))
	leave(connect(nextOwnPassword))
	connect(nextSlot)
}

// TestNewerPasswordOfNetworkProfile checks that the password of the station does
// not end a password that the network profile got after it.
func TestNewerPasswordOfNetworkProfile(t *testing.T) {
	const last = 5

	prove(t, rule{
		version: ocpp21,
		source:  "A00.FR.207, B09.FR.18, B09.FR.27, the answer got lost",
		text: "The CSMS SHALL validate that Charging Station identity and " +
			"the Basic Authentication password match with username and " +
			"password in the authorization header of the connection request.",
		check: keepsNewerSlot,
		fault: fault{door: func(_ *probe, number int, at door) door {
			if number < last {
				return at
			}

			return door{password: "a-password-of-nobody"}
		}},
	})
}

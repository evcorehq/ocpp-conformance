//go:build e2e

package strict_test

import (
	"context"
	"strings"
	"testing"

	decider21 "github.com/evcorehq/ocppapi/ocpp21/decider"
	messages21 "github.com/evcorehq/ocppapi/ocpp21/messages"
)

func (csms21) NotifyEVChargingNeeds(
	_ context.Context, request *decider21.NotifyEVChargingNeedsRequest,
) (*decider21.NotifyEVChargingNeedsResponse, error) {
	answer := &messages21.NotifyEVChargingNeedsResponse{}
	err := decision(request.GetStationId(), answer)

	return &decider21.NotifyEVChargingNeedsResponse{Response: answer}, err
}

// confused is the fault of a CSMS that sends the wrong one of two statuses.
func confused(right, wrong string) fault {
	return fault{receive: func(text string) []string {
		return []string{strings.ReplaceAll(text, right, wrong)}
	}}
}

// TestNoScheduleFitsTheISO15118Version checks the answer to an EV that gets no
// charging schedule. Its status depends on the version of ISO 15118.
func TestNoScheduleFitsTheISO15118Version(t *testing.T) {
	const (
		rejected  = "Rejected"
		noProfile = "NoChargingProfile"
	)

	// unscheduled answers the needs of the EV with a status.
	unscheduled := func(transfer, needs, right, wrong string) answering {
		return answering{
			action: "NotifyEVChargingNeeds",
			request: `{"evseId":1,"chargingNeeds":{` +
				`"requestedEnergyTransfer":"` + transfer + `",` + needs + `}}`,
			open: `{"status":"NOTIFY_EV_CHARGING_NEEDS_STATUS_ENUM_TYPE_`,
			end:  `"}`, right: right, wrong: wrong,
			named: func(value string) string {
				return strings.ReplaceAll(strings.ToUpper(value),
					strings.ToUpper(noProfile), "NO_CHARGING_PROFILE")
			},
		}
	}
	part2 := unscheduled(
		"DC", `"dcChargingParameters":{"evMaxCurrent":200,"evMaxVoltage":400}`,
		rejected, noProfile,
	)
	part20 := unscheduled(
		"DC", `"controlMode":"DynamicControl",`+
			`"v2xChargingParameters":{"maxChargePower":8000}`,
		noProfile, rejected,
	)
	// The energy transfer is one of ISO 15118-20. Without a controlMode, the
	// EV is in scheduled control mode (K17.FR.07).
	scheduled := unscheduled(
		"DC_ACDP",
		`"dcChargingParameters":{"evMaxCurrent":200,"evMaxVoltage":400}`,
		noProfile, rejected,
	)
	// keeps checks that the station gets NoChargingProfile when the CSMS
	// decides that.
	keeps := func(given answering) func(*probe) {
		return func(p *probe) {
			one := accepted(p)
			decided.Store(one.id, given.with(noProfile))

			got := string(one.result(given.action, given.request))
			if !strings.Contains(got, `"`+noProfile+`"`) {
				p.fatalf("the station got %s", got)
			}
		}
	}

	prove(
		t,
		rule{
			version: ocpp21, source: "K15.FR.04",
			text: "If the CSMS is not going to provide a charging schedule, " +
				"it SHALL indicate this by setting the status field in the " +
				"NotifyEVChargingNeedsResponse to Rejected.",
			check: neverAnswered(part2), fault: confused(rejected, noProfile),
		},
		rule{
			version: ocpp21, source: "K19.FR.04",
			text: "If the CSMS is not going to provide a charging schedule, " +
				"it SHALL indicate this by setting the status field in the " +
				"NotifyEVChargingNeedsResponse to NoChargingProfile.",
			check: keeps(part20), fault: confused(noProfile, rejected),
		},
		rule{
			version: ocpp21,
			source:  "K18.FR.04, energy transfer of ISO 15118-20, no controlMode",
			text: "If the CSMS is not able to provide a charging schedule, " +
				"it SHALL indicate this by setting the status field in the " +
				"NotifyEVChargingNeedsResponse to NoChargingProfile.",
			check: keeps(scheduled), fault: confused(noProfile, rejected),
		},
	)
}

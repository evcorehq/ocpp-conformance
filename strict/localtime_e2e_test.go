//go:build e2e

package strict_test

import (
	"strings"
	"testing"
)

// TestLocalTimeKeepsItsHour checks that a charging schedule in local time
// starts at the hour that the operator gave. The station disregards the offset,
// so a CSMS that converts the time to UTC moves the schedule.
func TestLocalTimeKeepsItsHour(t *testing.T) {
	const (
		action = "SetChargingProfile"
		local  = "2026-07-25T10:00:00"
		moved  = "2026-07-25T08:00:00"

		open = `{"evseId":1,"chargingProfile":{"id":1,"stackLevel":0,` +
			`"chargingProfilePurpose":"TxDefaultProfile",` +
			`"chargingProfileKind":"Absolute","chargingSchedule":[{"id":1,` +
			`"chargingRateUnit":"W","useLocalTime":true,` +
			`"chargingSchedulePeriod":[{"startPeriod":0,"limit":1000}],` +
			`"startSchedule":"`
		end = `"}]}}`
	)

	var rules []rule

	for _, zone := range []string{"+02:00", "-05:30", "Z"} {
		rules = append(rules, rule{
			version: ocpp21,
			source:  "K01.FR.90, offset " + zone,
			text: "Charging Station SHALL treat the time in startSchedule as " +
				"an unqualified local time, disregarding any time zone " +
				`offset or "Z" postfix`,
			check: func(p *probe) {
				one := accepted(p)
				one.command(action, open+local+zone+end)

				got := one.gets(action, statusAccepted)
				if !holds(got.text, local) ||
					!holds(got.text, "useLocalTime:true") {
					p.fatalf("the schedule starts at another hour: %s",
						got.text)
				}
			},
			fault: fault{receive: func(text string) []string {
				return []string{strings.ReplaceAll(text, local, moved)}
			}},
		})
	}

	prove(t, rules...)
}

//go:build e2e

package strict_test

import "testing"

// notAskedFor is the answer to a message that a pending station may not send.
const notAskedFor = "SecurityError"

// meterValues is a MeterValues of the version of the probe, outside a
// transaction, for the EVSE or connector with this number.
func meterValues(p *probe, number string) string {
	place, value := `"evseId":`+number, `1`
	if p.version == ocpp16 {
		place, value = `"connectorId":`+number, `"1"`
	}

	return `{` + place + `,"meterValue":[{"timestamp":"` + now() +
		`","sampledValue":[{"value":` + value + `}]}]}`
}

// bootsToPending connects a station that the CSMS has not answered yet, because
// it runs since before the CSMS knew it, and lets before act on it. Then the
// station reboots and gets Pending.
func bootsToPending(p *probe, before func(*station)) *station {
	return rebootAfter(p, connect(p, "pending"), before)
}

// rebootAfter lets before act on the station, and boots it on a new connection,
// where it gets Pending.
func rebootAfter(p *probe, one *station, before func(*station)) *station {
	before(one)

	_ = one.socket.CloseNow()

	next, status, err := dial(p, one.id, p.version)
	if err != nil {
		p.fatalf("connect again: HTTP %d: %v", status, err)
	}

	if got := next.boot(); got != "Pending" {
		p.fatalf("boot: got status %s, want Pending", got)
	}

	return next
}

// askForMeterValues lets the CSMS ask for the MeterValues of every connector or
// EVSE. The station accepts that.
func askForMeterValues(one *station) {
	one.command("TriggerMessage", `{"requestedMessage":"MeterValues"}`)

	request := one.want("TriggerMessage")
	if request.action != "TriggerMessage" {
		one.probe.fatalf("got %s, want a TriggerMessage", request.text)
	}

	one.answer(request, statusAccepted)
}

// doneTriggerEndsWithBoot sends what the CSMS asked the station for.
// After a reboot nobody asked the pending station for the same message.
func doneTriggerEndsWithBoot(p *probe) {
	one := bootsToPending(p, func(one *station) {
		askForMeterValues(one)
		one.result("MeterValues", meterValues(p, "1"))
	})
	one.refused("MeterValues", meterValues(p, "1"), notAskedFor)
}

// openTriggerOutlivesBoot boots after the station accepted the trigger and
// before it sent the message, which it may still send. The CSMS asked before the
// station sent its BootNotification on the new connection.
func openTriggerOutlivesBoot(p *probe) {
	one := connect(p, "pending")
	askForMeterValues(one)

	if got := one.boot(); got != "Pending" {
		p.fatalf("boot: got status %s, want Pending", got)
	}

	one.result("MeterValues", meterValues(p, "1"))
}

// triggerCountsOncePerEVSE asks a pending station for the MeterValues of every
// EVSE: F06.FR.11 reads a trigger without an EVSE so. The station sends one
// message for each of two EVSEs, and then a second one for the first.
func triggerCountsOncePerEVSE(p *probe) {
	one := connect(p, "pending")
	if got := one.boot(); got != "Pending" {
		p.fatalf("boot: got status %s, want Pending", got)
	}

	askForMeterValues(one)
	one.result("MeterValues", meterValues(p, "1"))
	one.result("MeterValues", meterValues(p, "2"))
	one.refused("MeterValues", meterValues(p, "1"), notAskedFor)
}

// TestTriggerForEveryEVSE checks what a trigger for every EVSE or connector
// allows a pending station, also when the trigger is older than the boot.
func TestTriggerForEveryEVSE(t *testing.T) {
	const (
		answer = "a message triggered by one of the following messages: " +
			"TriggerMessageRequest, GetBaseReportRequest, GetReportRequest."
		refuse = "The CSMS SHALL respond with RPC Framework: CALLERROR: " +
			"SecurityError."
		answer16 = "The Charge Point SHALL NOT send request messages to the " +
			"Central System unless it has been instructed by the Central " +
			"System to do so with a TriggerMessage.req request."
		refuse16 = "the Central System is RECOMMENDED to respond with and " +
			"RPC CallError: SecurityError."
	)

	var rules []rule

	for _, version := range []string{ocpp16, ocpp201, ocpp21} {
		source, yes, no := "B02.FR.09", answer, refuse
		if version == ocpp16 {
			source, yes, no = "section 4.2 and OCPP-J errata 3.8",
				answer16, refuse16
		}

		rules = append(rules, rule{
			version: version, source: source + ", trigger done before the boot",
			text: no, check: doneTriggerEndsWithBoot,
			fault: replace(notAskedFor, "GenericError"),
		}, rule{
			version: version, source: source + ", trigger open at the boot",
			text: yes, check: openTriggerOutlivesBoot,
			fault: fault{receive: refuseAnswer},
		})
	}

	for _, version := range []string{ocpp201, ocpp21} {
		rules = append(rules, rule{
			version: version, source: "B02.FR.09, second message of an EVSE",
			text: refuse, check: triggerCountsOncePerEVSE,
			fault: replace(notAskedFor, "GenericError"),
		})
	}

	prove(t, rules...)
}

//go:build e2e

package strict_test

import (
	"strings"
	"testing"
)

// securityError is the answer to a station that is not accepted.
const securityError = "SecurityError"

// refusedUntilAccepted checks that a station with this status of the boot can
// send nothing else.
func refusedUntilAccepted(prefix, status string) func(*probe) {
	return func(p *probe) {
		one := connect(p, prefix)

		if got := one.boot(); got != status {
			p.fatalf("boot: got status %s, want %s", got, status)
		}

		one.refused("Heartbeat", "{}", securityError)
	}
}

// TestNoCallBeforeAccepted checks the answer to a station that is not
// accepted.
func TestNoCallBeforeAccepted(t *testing.T) {
	const text = "CSMS SHALL respond with RPC Framework: CALLERROR: " +
		"SecurityError."

	wrong := replace(securityError, "GenericError")
	pending := refusedUntilAccepted("pending", "Pending")
	rejected := refusedUntilAccepted("rejected", "Rejected")

	prove(t, rule{
		version: ocpp201, source: "B02.FR.09", text: "The " + text,
		check: pending, fault: wrong,
	}, rule{
		version: ocpp201, source: "B03.FR.07", text: text,
		check: rejected, fault: wrong,
	}, rule{
		version: ocpp21, source: "B02.FR.09", text: "The " + text,
		check: pending, fault: wrong,
	}, rule{
		version: ocpp21, source: "B03.FR.07", text: text,
		check: rejected, fault: wrong,
	})
}

// leftAlone asks for a command to a rejected station, which must not get it.
func leftAlone(p *probe) {
	one := connect(p, "rejected")

	if got := one.boot(); got != "Rejected" {
		p.fatalf("boot: got status %s, want Rejected", got)
	}

	done := one.command("ClearCache", "{}")
	one.quiet("the CSMS starts no message to a rejected station")

	err := <-done
	if err == nil {
		p.fatalf("the command to a rejected station reports success")
	}
}

// TestNoCallToRejectedStation checks that the engine leaves a rejected
// station alone.
func TestNoCallToRejectedStation(t *testing.T) {
	const text = "When the CSMS has Rejected the BootNotificationRequest " +
		"from the Charging Station. | The CSMS SHALL NOT initiate any " +
		"messages."

	pushy := fault{receive: func(frame string) []string {
		if strings.Contains(frame, "Rejected") {
			return []string{frame, `[2,"pushy","ClearCache",{}]`}
		}

		return []string{frame}
	}}

	prove(t, rule{
		version: ocpp16, source: "section 4.2",
		text: "While Rejected, the Charge Point SHALL NOT respond to any " +
			"Central System initiated message. the Central System SHOULD " +
			"NOT initiate any.",
		check: leftAlone, fault: pushy,
	}, rule{
		version: ocpp201, source: "B03.FR.03", text: text,
		check: leftAlone, fault: pushy,
	}, rule{
		version: ocpp21, source: "B03.FR.03", text: text,
		check: leftAlone, fault: pushy,
	})
}

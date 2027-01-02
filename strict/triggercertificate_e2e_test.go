//go:build e2e

package strict_test

import "testing"

// signCertificate is a SignCertificateRequest for the certificateType, or for
// none when it is empty.
func signCertificate(certificateType string) string {
	if certificateType == "" {
		return `{"csr":"x"}`
	}

	return `{"csr":"x","certificateType":"` + certificateType + `"}`
}

// asksForCertificate boots a pending station, which accepts a trigger for the
// certificate.
func asksForCertificate(p *probe, requestedMessage string) *station {
	one := connect(p, "pending")
	if got := one.boot(); got != "Pending" {
		p.fatalf("boot: got status %s, want Pending", got)
	}

	one.command("TriggerMessage",
		`{"requestedMessage":"`+requestedMessage+`"}`)
	one.answer(one.want("TriggerMessage"), statusAccepted)

	return one
}

// TestTriggerForOneCertificate checks which certificate a trigger lets a pending
// station ask for.
func TestTriggerForOneCertificate(t *testing.T) {
	const (
		station, v2g = "ChargingStationCertificate", "V2GCertificate"
		action       = "SignCertificate"
		code         = "SecurityError"
		refuse       = "The CSMS SHALL respond with RPC Framework: " +
			"CALLERROR: SecurityError."
		answer = "The Charging Station SHALL set the certificateType field " +
			"in the SignCertificateRequest to the certificate for which the " +
			"update was triggered."
	)

	var rules []rule

	for _, version := range []string{ocpp201, ocpp21} {
		for _, one := range []struct{ trigger, right, wrong string }{
			{"SignChargingStationCertificate", station, v2g},
			{"SignV2GCertificate", v2g, station},
		} {
			rules = append(rules, rule{
				version: version,
				source:  "B02.FR.09, " + one.trigger + ", other certificate",
				text:    refuse,
				check: func(p *probe) {
					asksForCertificate(p, one.trigger).
						refused(action, signCertificate(one.wrong), code)
				},
				fault: replace(code, "GenericError"),
			}, rule{
				version: version,
				source:  "A02.FR.13, " + one.trigger,
				text:    answer,
				check: func(p *probe) {
					// A trigger asks for a request that may name no type.
					asked := asksForCertificate(p, one.trigger)
					asked.result(action, signCertificate(""))
					asked.result(action, signCertificate(one.right))
				},
				fault: fault{receive: refuseAnswer},
			})
		}
	}

	prove(t, rules...)
}

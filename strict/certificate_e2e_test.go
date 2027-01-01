//go:build e2e

package strict_test

import "testing"

// pemKey is a JSON string with a private key and a certificate, the worst text
// that a CSMS can give as a certificate by mistake. The lines of the key are
// indented, so some PEM readers do not see it.
const pemKey = `"  -----BEGIN PRIVATE KEY-----\n  MAA=\n` +
	`  -----END PRIVATE KEY-----\n-----BEGIN CERTIFICATE-----\nMAA=\n` +
	`-----END CERTIFICATE-----\n"`

// TestOnlyPEMCertificatesAreSent checks each request that has a certificate. It
// gives the engine a certificate in PEM format, which must arrive, and then a
// private key, which must not.
func TestOnlyPEMCertificatesAreSent(t *testing.T) {
	const firmware = `{"requestId":1,"firmware":{` +
		`"location":"https://example.com/fw",` +
		`"retrieveDateTime":"2027-01-02T00:00:00Z",` +
		`"signature":"c2ln","signingCertificate":`

	var rules []rule

	for _, version := range []string{ocpp16, ocpp201, ocpp21} {
		update := "UpdateFirmware"
		if version == ocpp16 {
			update = "SignedUpdateFirmware"
		}

		for _, command := range []forbidden{
			withKey("CertificateSigned", `{"certificateChain":`, `}`),
			withKey("InstallCertificate", `{"certificateType":`+
				`"ManufacturerRootCertificate","certificate":`, `}`),
			withKey("UpdateFirmware", firmware, `}}`).as(update),
		} {
			rules = append(rules, rule{
				version: version, source: "A00.FR.507, " + command.action,
				text: "The certificates SHALL be stored and transmitted in " +
					"the X.509 format encoded in Privacy-Enhanced Mail (PEM) " +
					"format.",
				check: neverSent(command), fault: sendsIt(command),
			})
		}
	}

	prove(t, rules...)
}

// withKey is a command with a certificate between open and end, and the same
// command with a private key in its place.
func withKey(command, open, end string) forbidden {
	return forbidden{
		command: command, action: command,
		allowed: open + pemCertificate + end, payload: open + pemKey + end,
		answer: statusAccepted,
		holds: "-----BEGIN CERTIFICATE-----\nMAA=\n" +
			"-----END CERTIFICATE-----\n",
	}
}

// as returns the command with another Action on the wire.
func (f forbidden) as(action string) forbidden {
	f.action = action

	return f
}

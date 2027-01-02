//go:build e2e

package strict_test

import "testing"

const (
	// pemKey is a JSON string with a private key, the worst text that a CSMS
	// can give as a certificate by mistake.
	pemKey = `"-----BEGIN PRIVATE KEY-----\nMAA=\n` +
		`-----END PRIVATE KEY-----\n"`
	// indentedKey has the key with indented lines, which some PEM readers do
	// not see, and then a certificate.
	indentedKey = `"  -----BEGIN PRIVATE KEY-----\n  MAA=\n` +
		`  -----END PRIVATE KEY-----\n-----BEGIN CERTIFICATE-----\nMAA=\n` +
		`-----END CERTIFICATE-----\n"`
)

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

		for name, key := range map[string]string{
			"private key": pemKey, "indented private key": indentedKey,
		} {
			for _, command := range []forbidden{
				withKey("CertificateSigned", `{"certificateChain":`, key, `}`),
				withKey("InstallCertificate", `{"certificateType":`+
					`"ManufacturerRootCertificate","certificate":`, key, `}`),
				withKey("UpdateFirmware", firmware, key, `}}`).as(update),
			} {
				rules = append(rules, rule{
					version: version,
					source:  "A00.FR.507, " + command.action + ", " + name,
					text: "The certificates SHALL be stored and transmitted " +
						"in the X.509 format encoded in Privacy-Enhanced " +
						"Mail (PEM) format.",
					check: neverSent(command), fault: sendsIt(command),
				})
			}
		}
	}

	prove(t, rules...)
}

// withKey is a command with a certificate between open and end, and the same
// command with key in its place.
func withKey(command, open, key, end string) forbidden {
	return forbidden{
		command: command, action: command,
		allowed: open + pemCertificate + end, payload: open + key + end,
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

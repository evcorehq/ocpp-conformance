//go:build e2e

package strict_test

import (
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"testing"
)

const (
	oldPassword = "old-password-1234"
	newPassword = "new-password-5678"
	// serialNumber is the one of every station with a certificate.
	serialNumber = "SN-0001"
)

// secured is a station of security profile 3 with a certificate of the CA.
func secured(p *probe, by authority, commonName string, number int64) door {
	certificate, err := by.issue(commonName, number)
	if err != nil {
		p.t.Fatal(err)
	}

	at := encrypted()
	at.config.Certificates = []tls.Certificate{certificate}

	return at
}

// encrypted is a station with TLS and without a certificate.
func encrypted() door {
	roots := x509.NewCertPool()
	roots.AddCert(stationCA.certificate)

	return door{config: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}}
}

// registerSecure adds a station of security profile 3 whose certificate must
// hold serialNumber.
func registerSecure(p *probe) string {
	id := identity("accepted")
	registerWith(p, id, `"securityProfile":3,"certificateSubject":{`+
		`"serialNumber":"`+serialNumber+`","organizationName":"`+
		operator+`"}`)

	return id
}

// refusedAt ends the check when the station gets a connection.
func refusedAt(p *probe, id string, at door) {
	_, status, err := dialAt(p, id, p.version, at)
	if err == nil {
		p.fatalf("the engine takes the connection: HTTP %d", status)
	}
}

// takenAt opens a connection that the engine must take.
func takenAt(p *probe, id string, at door) *station {
	one, status, err := dialAt(p, id, p.version, at)
	if err != nil {
		p.fatalf("connect: HTTP %d: %v", status, err)
	}

	return one
}

// prove2x proves rules that OCPP 2.0.1 and 2.1 share.
func prove2x(t *testing.T, shared ...rule) {
	t.Helper()

	var rules []rule

	for _, version := range []string{ocpp201, ocpp21} {
		for _, one := range shared {
			one.version = version
			rules = append(rules, one)
		}
	}

	prove(t, rules...)
}

// TestWrongPasswordIsRefused checks the password of security profile 1.
func TestWrongPasswordIsRefused(t *testing.T) {
	prove2x(t, rule{
		source: "A00.FR.207",
		text: "The CSMS SHALL validate that Charging Station identity and " +
			"the Basic Authentication password match with username and " +
			"password in the authorization header of the connection request.",
		check: func(p *probe) {
			id := identity("password")
			registerWith(p, id, `"securityProfile":1,"basicAuthPassword":"`+
				oldPassword+`"`)

			_, status, _ := dialAt(p, id, p.version, door{password: newPassword})
			if status != http.StatusUnauthorized {
				p.fatalf("got HTTP %d, want 401", status)
			}
		},
		fault: fault{door: func(*probe, int, door) door {
			return door{password: oldPassword}
		}},
	})
}

// changesPassword sends a new password. The station answers with the status, and
// connects again with the old one.
func changesPassword(p *probe, status string) (string, door) {
	id := identity("accepted")
	registerWith(p, id, `"securityProfile":1,"basicAuthPassword":"`+
		oldPassword+`"`)

	old := door{password: oldPassword}
	one := takenAt(p, id, old)
	one.boot()

	one.sets(`"component":{"name":"SecurityCtrlr"}`, newPassword, status)

	return id, old
}

// sets sends a new password for the component. The station answers with the
// status.
func (s *station) sets(component, password, status string) {
	variable := component + `,"variable":{"name":"BasicAuthPassword"}`

	done := s.command("SetVariables", `{"setVariableData":[{`+
		`"attributeValue":"`+password+`",`+variable+`}]}`)
	s.answer(s.want("SetVariables"), `{"setVariableResult":[{`+
		`"attributeStatus":"`+status+`",`+variable+`}]}`)

	err := <-done
	if err != nil {
		s.probe.fatalf("command: %v", err)
	}
}

// from is a fault of each connection from the one with the number first.
func from(first int, changed door) fault {
	return fault{door: func(_ *probe, number int, at door) door {
		if number < first {
			return at
		}

		return changed
	}}
}

// TestPasswordChange checks which password the engine takes after a change.
func TestPasswordChange(t *testing.T) {
	prove2x(t, rule{
		source: "A01.FR.03",
		text: "The CSMS SHALL assume that the authorization key change was " +
			"successful, and no longer accept the credentials previously " +
			"used by the Charging Station.",
		check: func(p *probe) {
			id, old := changesPassword(p, "Accepted")
			refusedAt(p, id, old)
		},
		fault: from(2, door{password: newPassword}),
	}, rule{
		source: "A01.FR.04",
		text: "The CSMS SHALL assume that the Charging Station has NOT " +
			"changed the password. Therefore the CSMS SHALL keep accepting " +
			"the old credentials.",
		check: func(p *probe) {
			id, old := changesPassword(p, "Rejected")
			takenAt(p, id, old)
		},
		fault: from(2, door{password: newPassword}),
	})
}

// keepsPasswordOfProfile gives network profile 1 the password of the whole
// station. The station then connects through a profile without a password, so
// it uses the one of the whole station (B09.FR.16). A new password for the
// whole station clears only the password of the profile in use (B09.FR.27), so
// the one of profile 1 stays right.
func keepsPasswordOfProfile(p *probe) {
	const (
		profile = `"component":{"name":"NetworkConfiguration","instance":"1"}`
		whole   = `"component":{"name":"SecurityCtrlr"}`
		first   = "password-of-profile-1"
	)

	id := identity("accepted")
	registerWith(p, id, `"securityProfile":1,"basicAuthPassword":"`+
		oldPassword+`"`)

	shared := door{password: oldPassword}
	one := takenAt(p, id, shared)
	one.boot()
	one.sets(profile, first, "Accepted")
	takenAt(p, id, door{password: first}).sets(profile, oldPassword, "Accepted")
	takenAt(p, id, shared).sets(whole, newPassword, "Accepted")
	takenAt(p, id, shared)
}

// TestPasswordOfNetworkProfile checks that the engine keeps the password of a
// network profile that the station still has.
func TestPasswordOfNetworkProfile(t *testing.T) {
	const lastConnection = 4

	prove(t, rule{
		version: ocpp21, source: "A00.FR.207, shared password",
		text: "The CSMS SHALL validate that Charging Station identity and " +
			"the Basic Authentication password match with username and " +
			"password in the authorization header of the connection request.",
		check: keepsPasswordOfProfile,
		fault: from(lastConnection, door{password: "a-password-of-nobody"}),
	})
}

// good is the fault that gives the station a valid certificate.
var good = fault{door: func(p *probe, _ int, _ door) door {
	return secured(p, stationCA, serialNumber, 0)
}}

// TestWrongCertificateIsRefused checks the certificate of security profile 3.
func TestWrongCertificateIsRefused(t *testing.T) {
	const (
		terminate = "If the Charging Station does not own a valid " +
			"certificate, or if the certification path is invalid | The " +
			"CSMS SHALL terminate the connection."
		validity = "The CSMS SHALL verify the validity of the certificate " +
			"with the certificate authority server."
	)

	prove2x(t, rule{
		source: "A00.FR.405",
		text: "The CSMS SHALL verify that the certificate belongs to this " +
			"Charging Station by checking that the CN (commonName) RDN in " +
			"the subject field of the certificate contains the unique " +
			"serial number of the Charging Station",
		check: func(p *probe) {
			refusedAt(p, registerSecure(p),
				secured(p, stationCA, "SN-OTHER", 0))
		},
		fault: good,
	}, rule{
		source: "A00.FR.407, no certificate", text: terminate,
		check: func(p *probe) {
			refusedAt(p, registerSecure(p), encrypted())
		},
		fault: good,
	}, rule{
		source: "A00.FR.407, another CA", text: terminate,
		check: func(p *probe) {
			other, err := newAuthority()
			if err != nil {
				p.t.Fatal(err)
			}

			refusedAt(p, registerSecure(p), secured(p, other, serialNumber, 0))
		},
		fault: good,
	}, rule{
		source: "A00.FR.705", text: validity,
		check: func(p *probe) {
			refusedAt(p, registerSecure(p),
				secured(p, stationCA, serialNumber, revokedNumber))
		},
		fault: good,
	})
}

// TestOldTLSIsRefused checks the version of TLS.
func TestOldTLSIsRefused(t *testing.T) {
	prove2x(t, rule{
		source: "A00.FR.313",
		text: "The Charging Station and CSMS SHALL only use TLS v1.2 or " +
			"above.",
		check: func(p *probe) {
			old := secured(p, stationCA, serialNumber, 0)
			old.config.MinVersion = tls.VersionTLS10
			old.config.MaxVersion = tls.VersionTLS11
			refusedAt(p, registerSecure(p), old)
		},
		fault: good,
	})
}

// TestLowerProfileIsRefused connects without TLS after a connection with a
// certificate.
func TestLowerProfileIsRefused(t *testing.T) {
	prove2x(t, rule{
		source: "A05.FR.07",
		text: "The CSMS SHALL NOT allow the Charging Station to connect " +
			"with a lower security profile anymore.",
		check: func(p *probe) {
			id := registerSecure(p)
			takenAt(p, id, secured(p, stationCA, serialNumber, 0))
			refusedAt(p, id, door{})
		},
		fault: good,
	})
}

// TestSerialNumberOfBoot compares the serialNumber of a boot with the
// certificate. The field is optional, so a boot without one is right.
func TestSerialNumberOfBoot(t *testing.T) {
	prove2x(t, rule{
		source: "B01.FR.12",
		text: "the SerialNumber in the BootNotificationRequest does NOT " +
			"equal the Serial Number in the Certificate Common Name | The " +
			"CSMS SHALL close WebSocket connection.",
		check: func(p *probe) {
			one := takenAt(p, registerSecure(p),
				secured(p, stationCA, serialNumber, 0))
			one.send(`[2,"boot","BootNotification",{"reason":"PowerUp",` +
				`"chargingStation":{"vendorName":"V","model":"M",` +
				`"serialNumber":"SN-OTHER"}}]`)
			one.ended()
		},
		fault: fault{open: true},
	}, rule{
		source: "ChargingStationType, serialNumber",
		text: "| serialNumber | [string[0..25]](#214-primitive-datatypes) " +
			"| 0..1 | Optional. Vendor-specific device identifier. |",
		check: func(p *probe) {
			one := takenAt(p, registerSecure(p),
				secured(p, stationCA, serialNumber, 0))

			if status := one.boot(); status != "Accepted" {
				p.fatalf("boot without a serialNumber: got %s", status)
			}
		},
		fault: replace(`"Accepted"`, `"Rejected"`),
	})
}

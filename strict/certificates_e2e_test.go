//go:build e2e

package strict_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"
)

const (
	// operator is the organizationName of every certificate (A00.FR.404).
	operator = "Strictness suite"
	// validTime is how long a certificate is valid.
	validTime = 24 * time.Hour
	// revokedNumber is the serial number of the certificate that the
	// revocation list holds. The others count from firstNumber.
	revokedNumber = 1000
	firstNumber   = 2000
	onlyOwner     = 0o600
)

// authority is a CA that signs the certificates of a test.
type authority struct {
	certificate *x509.Certificate
	key         *ecdsa.PrivateKey
}

// certificates numbers the certificates of all authorities.
var certificates atomic.Int64

// stationCA signs the certificates that the engine takes. TestMain sets it.
var stationCA authority

// newAuthority makes a CA with a key of its own.
func newAuthority() (authority, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return authority{}, fmt.Errorf("key of the CA: %w", err)
	}

	template := newTemplate("Strictness CA", firstNumber-1)
	template.IsCA = true
	template.BasicConstraintsValid = true
	template.KeyUsage = x509.KeyUsageCertSign | x509.KeyUsageCRLSign

	der, err := x509.CreateCertificate(
		rand.Reader, template, template, key.Public(), key,
	)
	if err != nil {
		return authority{}, fmt.Errorf("certificate of the CA: %w", err)
	}

	certificate, err := x509.ParseCertificate(der)
	if err != nil {
		return authority{}, fmt.Errorf("read the CA: %w", err)
	}

	return authority{certificate: certificate, key: key}, nil
}

// newTemplate describes a certificate of the operator.
func newTemplate(commonName string, number int64) *x509.Certificate {
	return &x509.Certificate{
		SerialNumber: big.NewInt(number),
		Subject: pkix.Name{
			CommonName: commonName, Organization: []string{operator},
		},
		NotBefore: time.Now().Add(-time.Hour),
		NotAfter:  time.Now().Add(validTime),
	}
}

// issue signs a certificate for the commonName. The certificate number zero
// gets the next free number.
func (a authority) issue(commonName string, number int64) (
	tls.Certificate, error,
) {
	if number == 0 {
		number = firstNumber + certificates.Add(1)
	}

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("key: %w", err)
	}

	template := newTemplate(commonName, number)
	template.KeyUsage = x509.KeyUsageDigitalSignature
	template.ExtKeyUsage = []x509.ExtKeyUsage{
		x509.ExtKeyUsageClientAuth, x509.ExtKeyUsageServerAuth,
	}
	template.IPAddresses = []net.IP{net.IPv4(127, 0, 0, 1)}

	der, err := x509.CreateCertificate(
		rand.Reader, template, a.certificate, key.Public(), a.key,
	)
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("certificate: %w", err)
	}

	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, nil
}

// writeTLS makes the CA of the stations and the files of a gateway with TLS. It
// returns the settings that name these files.
func writeTLS(folder string) ([]string, error) {
	var err error

	stationCA, err = newAuthority()
	if err != nil {
		return nil, err
	}

	server, err := stationCA.issue("localhost", 0)
	if err != nil {
		return nil, err
	}

	key, err := x509.MarshalPKCS8PrivateKey(server.PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("key of the gateway: %w", err)
	}

	list, err := x509.CreateRevocationList(rand.Reader, &x509.RevocationList{
		Number:     big.NewInt(1),
		ThisUpdate: time.Now().Add(-time.Hour),
		NextUpdate: time.Now().Add(validTime),
		RevokedCertificateEntries: []x509.RevocationListEntry{{
			SerialNumber:   big.NewInt(revokedNumber),
			RevocationTime: time.Now().Add(-time.Hour),
		}},
	}, stationCA.certificate, stationCA.key)
	if err != nil {
		return nil, fmt.Errorf("revocation list: %w", err)
	}

	var settings []string

	for _, file := range []struct {
		setting, kind string
		der           []byte
	}{
		{"OCPP_TLS_CERT_FILE", "CERTIFICATE", server.Certificate[0]},
		{"OCPP_TLS_KEY_FILE", "PRIVATE KEY", key},
		{"OCPP_STATION_CA_FILE", "CERTIFICATE", stationCA.certificate.Raw},
		{"OCPP_STATION_CRL_FILE", "X509 CRL", list},
	} {
		path := filepath.Join(folder, file.setting+".pem")
		text := pem.EncodeToMemory(&pem.Block{Type: file.kind, Bytes: file.der})

		err = os.WriteFile(path, text, onlyOwner)
		if err != nil {
			return nil, fmt.Errorf("write: %w", err)
		}

		settings = append(settings, file.setting+"="+path)
	}

	return settings, nil
}

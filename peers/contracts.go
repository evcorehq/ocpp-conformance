package peers

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"time"
)

// The eMAIDs of the contract certificates: their commonName.
const (
	// ValidEMAID is the one of the contract that is valid.
	ValidEMAID = "DEEVCC00000001C"
	// RevokedEMAID is the one of the contract that is revoked.
	RevokedEMAID = "DEEVCC000000029"
)

const (
	// certificateLifetime is how long the certificates are valid.
	certificateLifetime = 7 * 24 * time.Hour
	// clockSkew is how long before now the certificates are valid already.
	clockSkew = time.Hour
	// serialBits is the length of the random part of a serial number.
	serialBits = 112
	// lowSerial and highSerial are the first byte of a serial number. DER puts
	// a zero byte before a number whose first bit is set, and OCPP leaves it
	// out. So a CSMS that asks an OCSP responder must add it again.
	lowSerial  = 0x40
	highSerial = 0xC0
	hexBase    = 16
	first      = 0
	one        = 1
)

// errNoSigner is returned for a V2G root with a key that cannot sign.
var errNoSigner = errors.New("peers: the key of the V2G root cannot sign")

// certificate is a certificate with its private key.
type certificate struct {
	*x509.Certificate

	key *ecdsa.PrivateKey
}

// Contracts holds the contract certificates of a run and their sub CA. Build it
// with [NewContracts]. It is safe for concurrent use.
type Contracts struct {
	subCA        certificate
	valid        certificate
	revoked      certificate
	root         *x509.Certificate
	rootSigner   crypto.Signer
	responderURL string
}

// NewContracts makes a sub CA below the V2G root in the two PEM files, and the
// contract certificates below that sub CA. Each certificate names responderURL
// as its OCSP responder. The valid contract has a serial number whose first bit
// is set, the other two do not, so that each run asks the same of a CSMS.
func NewContracts(
	rootCertPEM, rootKeyPEM []byte,
	responderURL string,
) (*Contracts, error) {
	pair, err := tls.X509KeyPair(rootCertPEM, rootKeyPEM)
	if err != nil {
		return nil, fmt.Errorf("peers: read the V2G root: %w", err)
	}

	root, err := x509.ParseCertificate(pair.Certificate[first])
	if err != nil {
		return nil, fmt.Errorf("peers: read the V2G root: %w", err)
	}

	signer, isSigner := pair.PrivateKey.(crypto.Signer)
	if !isSigner {
		return nil, errNoSigner
	}

	contracts := &Contracts{ //nolint:exhaustruct_v5 // filled below
		root: root, rootSigner: signer, responderURL: responderURL,
	}

	contracts.subCA, err = contracts.issue("Rig MO sub CA", lowSerial, nil)
	if err != nil {
		return nil, err
	}

	contracts.valid, err = contracts.issue(
		ValidEMAID, highSerial, &contracts.subCA)
	if err != nil {
		return nil, err
	}

	contracts.revoked, err = contracts.issue(
		RevokedEMAID, lowSerial, &contracts.subCA)
	if err != nil {
		return nil, err
	}

	return contracts, nil
}

// HashData is OCSPRequestDataType of OCPP 2.x (Part 2): what an OCSP responder
// needs to know a certificate.
type HashData struct {
	HashAlgorithm  string `json:"hashAlgorithm"`
	IssuerNameHash string `json:"issuerNameHash"`
	IssuerKeyHash  string `json:"issuerKeyHash"`
	SerialNumber   string `json:"serialNumber"`
	ResponderURL   string `json:"responderURL"` //nolint:tagliatelle // OCPP
}

// Values returns the values of the contracts for the stories, by name.
func (c *Contracts) Values() (map[string]any, error) {
	subCA, err := c.hashData(c.subCA.Certificate, c.root)
	if err != nil {
		return nil, err
	}

	valid, err := c.hashData(c.valid.Certificate, c.subCA.Certificate)
	if err != nil {
		return nil, err
	}

	revoked, err := c.hashData(c.revoked.Certificate, c.subCA.Certificate)
	if err != nil {
		return nil, err
	}

	return map[string]any{
		"contract-hash-data":         []HashData{valid, subCA},
		"revoked-contract-hash-data": []HashData{revoked, subCA},
		"sub-ca-hash-data":           subCA,
		"contract-certificate-chain": chainPEM(
			c.valid.Certificate, c.subCA.Certificate),
	}, nil
}

// hashData returns the hash data of a certificate (Part 2,
// CertificateHashDataType).
func (c *Contracts) hashData(
	subject, issuer *x509.Certificate,
) (HashData, error) {
	key, err := publicKeyBits(issuer)
	if err != nil {
		return HashData{}, err
	}

	name := sha256.Sum256(issuer.RawSubject)
	keyHash := sha256.Sum256(key)

	return HashData{
		HashAlgorithm:  "SHA256",
		IssuerNameHash: hex.EncodeToString(name[:]),
		IssuerKeyHash:  hex.EncodeToString(keyHash[:]),
		SerialNumber:   subject.SerialNumber.Text(hexBase),
		ResponderURL:   c.responderURL,
	}, nil
}

// publicKeyBits returns the subjectPublicKey of a certificate without its
// header: what the issuerKeyHash is the hash of (RFC 6960, section 4.1.1).
func publicKeyBits(certificate *x509.Certificate) ([]byte, error) {
	var info struct {
		Algorithm pkix.AlgorithmIdentifier
		PublicKey asn1.BitString
	}

	_, err := asn1.Unmarshal(certificate.RawSubjectPublicKeyInfo, &info)
	if err != nil {
		return nil, fmt.Errorf("peers: read a public key: %w", err)
	}

	return info.PublicKey.RightAlign(), nil
}

// chainPEM returns certificates in PEM, one after the other.
func chainPEM(certificates ...*x509.Certificate) string {
	text := new(bytes.Buffer)

	for _, link := range certificates {
		// A bytes.Buffer never returns an error.
		_ = pem.Encode(text, &pem.Block{
			Type: "CERTIFICATE", Headers: nil, Bytes: link.Raw,
		})
	}

	return text.String()
}

// issue makes a certificate: a contract certificate that issuer signs, or, with
// a nil issuer, a sub CA that the root signs. Its serial number starts with the
// byte lead.
func (c *Contracts) issue(
	name string,
	lead int64,
	issuer *certificate,
) (certificate, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return certificate{}, fmt.Errorf("peers: make a key: %w", err)
	}

	serial, err := rand.Int(
		rand.Reader, new(big.Int).Lsh(big.NewInt(one), serialBits))
	if err != nil {
		return certificate{}, fmt.Errorf("peers: make a serial number: %w", err)
	}

	serial.Or(serial, new(big.Int).Lsh(big.NewInt(lead), serialBits))

	template := &x509.Certificate{ //nolint:exhaustruct_v5 // defaults
		SerialNumber: serial,
		Subject: pkix.Name{ //nolint:exhaustruct_v5 // defaults
			CommonName: name, Organization: c.root.Subject.Organization,
		},
		NotBefore:             time.Now().Add(-clockSkew),
		NotAfter:              time.Now().Add(certificateLifetime),
		KeyUsage:              x509.KeyUsageDigitalSignature,
		BasicConstraintsValid: true,
		OCSPServer:            []string{c.responderURL},
	}

	parent, signer := c.root, c.rootSigner
	if issuer != nil {
		parent, signer = issuer.Certificate, crypto.Signer(issuer.key)
	} else {
		template.IsCA = true
		template.KeyUsage = x509.KeyUsageCertSign | x509.KeyUsageCRLSign
	}

	encoded, err := x509.CreateCertificate(
		rand.Reader, template, parent, &key.PublicKey, signer)
	if err != nil {
		return certificate{}, fmt.Errorf("peers: sign %s: %w", name, err)
	}

	signed, err := x509.ParseCertificate(encoded)
	if err != nil {
		return certificate{}, fmt.Errorf("peers: read %s: %w", name, err)
	}

	return certificate{Certificate: signed, key: key}, nil
}

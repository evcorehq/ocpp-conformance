//go:build !unit && !integration

package peers_test

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/ocpp-conformance/peers"
	"golang.org/x/crypto/ocsp"
)

const (
	responderURL = "http://localhost:8110/ocsp"
	pathOCSP     = "/ocsp"
	userName     = "station"
	password     = "a password"
	first        = 0
	second       = 1
	contracts    = 2
	hexBase      = 16
	rootSerial   = 1
)

// v2gRoot returns a root certificate and its key, in PEM.
//
//nolint:revive // the comment names both results
func v2gRoot(t *testing.T) ([]byte, []byte) {
	t.Helper()

	private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	template := &x509.Certificate{ //nolint:exhaustruct_v5 // defaults
		SerialNumber: big.NewInt(rootSerial),
		Subject: pkix.Name{ //nolint:exhaustruct_v5 // defaults
			CommonName: "Test V2G root",
		},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign,
	}

	encoded, err := x509.CreateCertificate(
		rand.Reader, template, template, &private.PublicKey, private)
	if err != nil {
		t.Fatal(err)
	}

	encodedKey, err := x509.MarshalPKCS8PrivateKey(private)
	if err != nil {
		t.Fatal(err)
	}

	return block("CERTIFICATE", encoded), block("PRIVATE KEY", encodedKey)
}

func block(kind string, data []byte) []byte {
	return pem.EncodeToMemory(
		&pem.Block{Type: kind, Headers: nil, Bytes: data})
}

// issued is what a test knows of the contracts of a run.
type issued struct {
	contracts *peers.Contracts
	root      *x509.Certificate
	values    map[string]any
}

func newIssued(t *testing.T) issued {
	t.Helper()

	certificate, key := v2gRoot(t)

	made, err := peers.NewContracts(certificate, key, responderURL)
	if err != nil {
		t.Fatal(err)
	}

	values, err := made.Values()
	if err != nil {
		t.Fatal(err)
	}

	return issued{
		contracts: made, root: parseChain(t, string(certificate))[first],
		values: values,
	}
}

func parseChain(t *testing.T, text string) []*x509.Certificate {
	t.Helper()

	var chain []*x509.Certificate

	for rest := []byte(text); ; {
		var next *pem.Block

		next, rest = pem.Decode(rest)
		if next == nil {
			return chain
		}

		certificate, err := x509.ParseCertificate(next.Bytes)
		if err != nil {
			t.Fatal(err)
		}

		chain = append(chain, certificate)
	}
}

func hashData(t *testing.T, value any) []peers.HashData {
	t.Helper()

	switch data := value.(type) {
	case peers.HashData:
		return []peers.HashData{data}
	case []peers.HashData:
		return data
	default:
		t.Fatalf("value = %T, want hash data", value)

		return nil
	}
}

// The contract certificate stands below the V2G root, and its commonName is
// the eMAID.
func TestContractChain(t *testing.T) {
	t.Parallel()

	made := newIssued(t)
	text := fmt.Sprint(made.values["contract-certificate-chain"])
	chain := parseChain(t, text)

	if len(chain) != contracts ||
		chain[first].Subject.CommonName != peers.ValidEMAID {
		t.Fatalf("chain = %v, want the contract and the sub CA", chain)
	}

	err := chain[first].CheckSignatureFrom(chain[second])
	if err != nil {
		t.Error(err)
	}

	err = chain[second].CheckSignatureFrom(made.root)
	if err != nil {
		t.Error(err)
	}
}

// askStatus asks the responder for the status of the certificate of data.
func askStatus(
	t *testing.T, made issued, data peers.HashData,
) *ocsp.Response {
	t.Helper()

	serial, ok := new(big.Int).SetString(data.SerialNumber, hexBase)
	if !ok {
		t.Fatalf("serial number = %s, want hexadecimal", data.SerialNumber)
	}

	hash := make([]byte, crypto.SHA256.Size())

	question, err := (&ocsp.Request{
		HashAlgorithm: crypto.SHA256, IssuerNameHash: hash,
		IssuerKeyHash: hash, SerialNumber: serial,
	}).Marshal()
	if err != nil {
		t.Fatal(err)
	}

	recorder := httptest.NewRecorder()
	made.contracts.Responder().
		ServeHTTP(recorder, httptest.NewRequestWithContext(
			t.Context(), http.MethodPost, pathOCSP, bytes.NewReader(question)))

	// Without an issuer, ParseResponse checks the signature with the
	// certificate in the response.
	answer, err := ocsp.ParseResponse(recorder.Body.Bytes(), nil)
	if err != nil {
		t.Fatalf("status %d: %v", recorder.Code, err)
	}

	return answer
}

// Only the valid contract has a serial number whose first bit is set. DER puts
// a zero byte before it, and OCPP leaves that out.
func TestSerialNumbers(t *testing.T) {
	t.Parallel()

	made := newIssued(t)
	valid := hashData(t, made.values["contract-hash-data"])
	revoked := hashData(t, made.values["revoked-contract-hash-data"])

	for name, test := range map[string]struct {
		data peers.HashData
		want string
	}{
		"valid":   {valid[first], "89abcdef"},
		"sub CA":  {valid[second], "1234567"},
		"revoked": {revoked[first], "1234567"},
	} {
		if !strings.Contains(test.want, test.data.SerialNumber[:second]) {
			t.Errorf("%s: serial number = %s, want one of %s first",
				name, test.data.SerialNumber, test.want)
		}
	}
}

// The responder knows the state of each certificate (use cases C07 and M06).
func TestResponder(t *testing.T) {
	t.Parallel()

	made := newIssued(t)
	unknown := hashData(t, made.values["sub-ca-hash-data"])[first]
	unknown.SerialNumber = "1"

	valid := hashData(t, made.values["contract-hash-data"])
	revoked := hashData(t, made.values["revoked-contract-hash-data"])

	for name, test := range map[string]struct {
		data peers.HashData
		want int
	}{
		"valid":   {valid[first], ocsp.Good},
		"sub CA":  {valid[second], ocsp.Good},
		"revoked": {revoked[first], ocsp.Revoked},
		"unknown": {unknown, ocsp.Unknown},
	} {
		got := askStatus(t, made, test.data)
		if got.Status != test.want {
			t.Errorf("%s: status = %d, want %d", name, got.Status, test.want)
		}

		if test.data.ResponderURL != responderURL {
			t.Errorf("%s: responder = %s", name, test.data.ResponderURL)
		}
	}
}

func TestResponderRefusesOtherRequests(t *testing.T) {
	t.Parallel()

	recorder := httptest.NewRecorder()
	newIssued(t).contracts.Responder().ServeHTTP(recorder,
		httptest.NewRequestWithContext(t.Context(), http.MethodPost, pathOCSP,
			strings.NewReader("no OCSP request")))

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", recorder.Code)
	}
}

func TestNewContractsRefusesABadRoot(t *testing.T) {
	t.Parallel()

	certificate, _ := v2gRoot(t)
	_, otherKey := v2gRoot(t)

	_, err := peers.NewContracts(certificate, otherKey, responderURL)
	if err == nil {
		t.Error("error = nil, want one for the key of another root")
	}
}

// failing is a file that breaks off.
type failing struct{}

func (failing) Read([]byte) (int, error) { return first, errBroken }

var errBroken = errors.New("broken")

// The log server takes a file by POST and PUT, and only with its user
// (N01.FR.26 to N01.FR.28).
func TestLogServer(t *testing.T) {
	t.Parallel()

	server := peers.NewLogServer(url.UserPassword(userName, password))

	for name, test := range map[string]struct {
		body             io.Reader
		method, password string
		want             int
	}{
		"POST": {
			strings.NewReader("log"), http.MethodPost, password,
			http.StatusCreated,
		},
		"PUT": {
			strings.NewReader("log"), http.MethodPut, password,
			http.StatusCreated,
		},
		"wrong password": {
			http.NoBody, http.MethodPut, "", http.StatusUnauthorized,
		},
		"GET": {
			http.NoBody, http.MethodGet, password,
			http.StatusMethodNotAllowed,
		},
		"broken file": {
			failing{}, http.MethodPut, password, http.StatusBadRequest,
		},
	} {
		request := httptest.NewRequestWithContext(
			t.Context(), test.method, "/logs/file", test.body)
		if test.password != "" {
			request.SetBasicAuth(userName, test.password)
		}

		recorder := httptest.NewRecorder()
		server.ServeHTTP(recorder, request)

		if recorder.Code != test.want {
			t.Errorf("%s: status = %d, want %d", name, recorder.Code, test.want)
		}
	}
}

func TestLogValues(t *testing.T) {
	t.Parallel()

	const user = "station:a%20password"

	values := peers.LogValues(
		url.UserPassword(userName, password), "a:1", "b:2")

	for name, want := range map[string]string{
		"http-log-location":  "http://" + user + "@a:1/logs/",
		"https-log-location": "https://" + user + "@b:2/logs/",
	} {
		if values[name] != want {
			t.Errorf("%s = %v, want %s", name, values[name], want)
		}
	}
}

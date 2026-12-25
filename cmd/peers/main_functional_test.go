//go:build !unit && !integration

package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	startTimeout = 5 * time.Second
	oneResult    = 1
	anyPort      = "127.0.0.1:0"
	filePerm     = 0o600
	locationHTTP = "http-log-location"
	locationTLS  = "https-log-location"
)

// settings writes a certificate that serves as V2G root and as TLS
// certificate, and returns the environment of the program with the pool that
// trusts it.
func settings(t *testing.T) (map[string]string, *x509.CertPool) {
	t.Helper()

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	subject := pkix.Name{} //nolint:exhaustruct_v5 // defaults
	subject.CommonName = "Test root"

	template := &x509.Certificate{ //nolint:exhaustruct_v5 // defaults
		SerialNumber:          big.NewInt(oneResult),
		Subject:               subject,
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		IPAddresses:           []net.IP{net.ParseIP("127.0.0.1")},
	}

	encoded, err := x509.CreateCertificate(
		rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}

	encodedKey, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}

	certificate := pem.EncodeToMemory(
		&pem.Block{Type: "CERTIFICATE", Headers: nil, Bytes: encoded})
	certFile := writeFile(t, "root.pem", certificate)
	keyFile := writeFile(t, "root.key", pem.EncodeToMemory(
		&pem.Block{Type: "PRIVATE KEY", Headers: nil, Bytes: encodedKey}))

	pool := x509.NewCertPool()
	pool.AppendCertsFromPEM(certificate)

	return map[string]string{
		"PEERS_LISTEN_ADDRESS":     anyPort,
		"PEERS_TLS_LISTEN_ADDRESS": anyPort,
		"PEERS_V2G_CA_CERT_FILE":   certFile,
		"PEERS_V2G_CA_KEY_FILE":    keyFile,
		"PEERS_TLS_CERT_FILE":      certFile,
		"PEERS_TLS_KEY_FILE":       keyFile,
	}, pool
}

func writeFile(t *testing.T, name string, data []byte) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)

	err := os.WriteFile(path, data, filePerm)
	if err != nil {
		t.Fatal(err)
	}

	return path
}

func env(values map[string]string) func(string) string {
	return func(name string) string { return values[name] }
}

// serve starts the program, and returns its addresses. The test stops it.
func serve(t *testing.T, values map[string]string) addresses {
	t.Helper()

	ctx, cancel := context.WithCancel(t.Context())
	ready := make(chan addresses, oneResult)
	done := make(chan error, oneResult)

	go func() {
		done <- run(ctx, env(values), slog.New(slog.DiscardHandler), ready)
	}()

	t.Cleanup(func() {
		cancel()

		err := <-done
		if err != nil {
			t.Errorf("run = %v, want nil after cancel", err)
		}
	})

	select {
	case bound := <-ready:
		return bound
	case <-time.After(startTimeout):
		t.Fatal("run did not start")

		return addresses{plain: "", secure: ""}
	}
}

// The values name the log servers, and both take a file at their location.
func TestRunServesTheValuesAndTheLogs(t *testing.T) {
	t.Parallel()

	values, pool := settings(t)
	bound := serve(t, values)
	client := &http.Client{ //nolint:exhaustruct_v5 // defaults
		Transport: &http.Transport{ //nolint:exhaustruct_v5 // defaults
			TLSClientConfig: &tls.Config{ //nolint:exhaustruct_v5 // defaults
				RootCAs: pool, MinVersion: tls.VersionTLS12,
			},
		},
	}

	_, body := do(
		t,
		client,
		http.MethodGet,
		"http://"+bound.plain+"/values.json",
	)

	var all map[string]any

	err := json.Unmarshal(body, &all)
	if err != nil {
		t.Fatal(err)
	}

	for name, host := range map[string]string{
		locationHTTP: bound.plain, locationTLS: bound.secure,
	} {
		location, err := url.Parse(fmt.Sprint(all[name]))
		if err != nil {
			t.Fatal(err)
		}

		// The default host has a fixed port; the test has another one.
		location.Host = host

		status, _ := do(t, client, http.MethodPut, location.String()+"a.log")
		if status != http.StatusCreated {
			t.Errorf("%s: status = %d, want 201", name, status)
		}
	}
}

func do(
	t *testing.T, client *http.Client, method, address string,
) (int, []byte) {
	t.Helper()

	req, err := http.NewRequestWithContext(
		t.Context(), method, address, strings.NewReader("log"))
	if err != nil {
		t.Fatal(err)
	}

	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}

	defer resp.Body.Close() //nolint:errcheck // the body is read below

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}

	return resp.StatusCode, body
}

func TestRunBadSettings(t *testing.T) {
	t.Parallel()

	good, _ := settings(t)
	noKey := writeFile(t, "no.key", []byte("no key"))

	for name, value := range map[string]string{
		"PEERS_LISTEN_ADDRESS":     "127.0.0.1:-1",
		"PEERS_TLS_LISTEN_ADDRESS": "127.0.0.1:-1",
		"PEERS_V2G_CA_CERT_FILE":   "",
		"PEERS_V2G_CA_KEY_FILE":    noKey,
		"PEERS_TLS_KEY_FILE":       noKey,
	} {
		bad := maps.Clone(good)
		bad[name] = value

		err := run(
			t.Context(), env(bad), slog.New(slog.DiscardHandler), nil)
		if err == nil {
			t.Errorf("run with %s = %q: want an error", name, value)
		}
	}
}

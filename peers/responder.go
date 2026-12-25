package peers

import (
	"crypto"
	"fmt"
	"io"
	"net/http"
	"time"

	"golang.org/x/crypto/ocsp"
)

const (
	// maxRequestBytes bounds how much of a request the servers read.
	maxRequestBytes = 1 << 20
	// responseLifetime is how long an OCSP response is valid.
	responseLifetime = time.Hour
)

// Responder returns the OCSP responder of the certificates of the contracts
// (RFC 6960, over HTTP POST). It says that the revoked contract is revoked,
// that the other certificates are good, and that it does not know any other
// one.
func (c *Contracts) Responder() http.Handler {
	return http.HandlerFunc(func(
		writer http.ResponseWriter, request *http.Request,
	) {
		body, err := io.ReadAll(
			http.MaxBytesReader(writer, request.Body, maxRequestBytes))
		if err != nil {
			http.Error(writer, "read the request", http.StatusBadRequest)

			return
		}

		response, err := c.respond(body)
		if err != nil {
			http.Error(writer, err.Error(), http.StatusBadRequest)

			return
		}

		writer.Header().Set("Content-Type", "application/ocsp-response")
		_, _ = writer.Write(response)
	})
}

// respond returns the signed response to a request, both in DER.
func (c *Contracts) respond(body []byte) ([]byte, error) {
	request, err := ocsp.ParseRequest(body)
	if err != nil {
		return nil, fmt.Errorf("peers: read the OCSP request: %w", err)
	}

	now := time.Now()
	answer := ocsp.Response{ //nolint:exhaustruct_v5 // defaults
		Status:       ocsp.Unknown,
		SerialNumber: request.SerialNumber,
		IssuerHash:   crypto.SHA256,
		ThisUpdate:   now.Add(-clockSkew),
		NextUpdate:   now.Add(responseLifetime),
	}

	// The issuer of a certificate signs its status.
	issuer := c.subCA.Certificate
	signer := crypto.Signer(c.subCA.key)

	switch request.SerialNumber.String() {
	case c.valid.SerialNumber.String():
		answer.Status = ocsp.Good
	case c.revoked.SerialNumber.String():
		answer.Status = ocsp.Revoked
		answer.RevokedAt = c.revoked.NotBefore
		answer.RevocationReason = ocsp.CessationOfOperation
	case c.subCA.SerialNumber.String():
		answer.Status = ocsp.Good
		issuer = c.root
		signer = c.rootSigner
	default:
	}

	// A requester that has only hash data takes the certificate of the signer
	// from the response.
	answer.Certificate = issuer

	response, err := ocsp.CreateResponse(issuer, issuer, answer, signer)
	if err != nil {
		return nil, fmt.Errorf("peers: sign the OCSP response: %w", err)
	}

	return response, nil
}

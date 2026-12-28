//go:build !unit && !integration

package citrineosv1_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/evcorehq/ocpp-conformance/citrineosv1"
	"github.com/evcorehq/octane-adapters/control"
)

// timeout bounds each request to the API of the CSMS.
const timeout = time.Minute

// Serve the control contract for CitrineOS v1.5.1. A program passes the Target
// to control.Run. This version speaks OCPP 2.0.1 only, so it has no QR code of
// OCPP 2.1 to scan, and the contract answers 501 there.
func ExampleNew() {
	client := new(http.Client)
	client.Timeout = timeout

	target := citrineosv1.New(citrineosv1.Config{
		HTTPClient: client,
		APIURL:     "http://citrine:8080",
		SchemaURL:  "http://graphql-engine:8080/v2/query",
	})

	handler := control.NewHandler(target, "a secret token")

	request := httptest.NewRequestWithContext(
		context.Background(), http.MethodPost,
		"/v1/stations/CS001/qr-code-scans",
		strings.NewReader(`{"evseId":1}`),
	)
	request.Header.Set("Authorization", "Bearer a secret token")

	answer := httptest.NewRecorder()
	handler.ServeHTTP(answer, request)
	fmt.Println(answer.Code, strings.Contains(
		answer.Body.String(), "not_supported",
	))
	// Output:
	// 501 true
}

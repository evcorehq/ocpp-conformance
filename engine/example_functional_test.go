//go:build !unit && !integration

package engine_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/evcorehq/ocpp-conformance/engine"
	"github.com/evcorehq/ocppapi/admin"
	"github.com/evcorehq/octane-adapters/control"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// timeout bounds each request to the API of the CSMS.
const timeout = time.Minute

// Serve the control contract for the engine and its reference CSMS. A program
// passes the Target to control.Run. Without WebPaymentSecret it cannot scan a
// QR code, so the contract answers 501 there.
func ExampleNew() {
	client := new(http.Client)
	client.Timeout = timeout

	conn, err := grpc.NewClient("core:8080",
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		fmt.Println(err)

		return
	}

	defer func() { _ = conn.Close() }()

	target, err := engine.New(engine.Config{
		HTTPClient:       client,
		CommandDone:      nil,
		Administration:   admin.NewAdministrationServiceClient(conn),
		ReferenceCSMSURL: "http://localhost:8081",
		WebPaymentSecret: "",
		CommandWait:      engine.DefaultCommandWait,
	})
	if err != nil {
		fmt.Println(err)

		return
	}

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

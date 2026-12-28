# engine

```go
import "github.com/evcorehq/ocpp-conformance/engine"
```

Package engine is the [control.Target] for the evcore OCPP engine: the core
(github.com/evcorehq/ocpp) with the reference CSMS
(github.com/evcorehq/reference-csms) as its CSMS.

The engine carries no code that exists only for tests. Every operation goes
through a public API:

- Provision an id token: the token API of the reference CSMS, PUT /tokens/{id}
  with the authorization status, the group, which is the parentIdTag, and the
  account of the driver (OCPP 2.1). The reference CSMS answers the engine's
  Decider calls from that table. The token API stores no expiry date, so a
  request that sets expiryDate gets [control.ErrNotSupported].
- Send a command: the operator commands of the reference CSMS, POST
  /stations/{id}/commands/{action} with the request payload, which it passes to
  the Command API of the station's version. It answers only with the station's
  answer, so [Target.SendCommand] waits a short time for an early refusal and
  otherwise lets the request finish in the background. An unknown action is
  [control.ErrNotSupported]; an unknown station is [control.ErrUnknownStation];
  an unknown route, which means a wrong URL or an older reference CSMS, is
  [control.ErrCSMSUnavailable]; and "engine failed", where the CALL may never
  have gone out, is [control.ErrCSMSRefused].
- Register a station: the Administration API of the engine. A station that
  exists gets the new security profile and password.
- Set the BootNotification answer: the reference CSMS, PUT
  /stations/{id}/boot-notification with the status and the interval.
- Limit a transaction and provide charging profiles (OCPP 2.1): the reference
  CSMS, PUT /stations/{id}/transaction-limit and PUT
  /stations/{id}/charging-profiles.
- Pay at a terminal (OCPP 2.1): the reference CSMS, POST
  /stations/{id}/payments, which answers after the station as a command does.
- Scan a QR code (OCPP 2.1): the payment page of the reference CSMS. The Target
  makes the address as a station does, with the one-time password of
  [Config].WebPaymentSecret, and pushes the button of the page.

## Example

Serve the control contract for the engine and its reference CSMS. A program
passes the Target to control.Run. Without WebPaymentSecret it cannot scan a QR
code, so the contract answers 501 there.

```go
package main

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
func main() {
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
}
```

Output:

```text
501 true
```

## Config

| Field | Type | What it holds |
| --- | --- | --- |
| `HTTPClient` | `*http.Client` | HTTPClient sends the requests. Its Timeout bounds a command too. nil means [http.DefaultClient]. |
| `CommandDone` | `func(stationID, action string, err error)` | CommandDone, when not nil, gets the outcome of each command whose request outlived SendCommand (see [Target.SendCommand]). |
| `Administration` | `admin.AdministrationServiceClient` | Administration is the client of the engine's Administration API, which registers the stations. Required. |
| `ReferenceCSMSURL` | `string` | ReferenceCSMSURL is the base URL of the HTTP API of the reference CSMS (token API and operator commands), for example <http://reference-csms:8081>. |
| `WebPaymentSecret` | `string` | WebPaymentSecret is the shared secret of the QR codes: the OCPP_WEB_PAYMENT_SECRET of the reference CSMS. When it is empty, ScanQRCode returns [control.ErrNotSupported]. |
| `CommandWait` | `time.Duration` | CommandWait is how long SendCommand waits for an early answer. 0 means [DefaultCommandWait]. |

## Reference

| Name | What it is |
| --- | --- |
| [`Config`](https://pkg.go.dev/github.com/evcorehq/ocpp-conformance/engine#Config) | Config is the configuration of a Target. |
| [`Target`](https://pkg.go.dev/github.com/evcorehq/ocpp-conformance/engine#Target) | Target implements control.Target for the evcore OCPP engine. |
| [`New`](https://pkg.go.dev/github.com/evcorehq/ocpp-conformance/engine#New) | New returns a Target for cfg. |
| [`DefaultCommandWait`](https://pkg.go.dev/github.com/evcorehq/ocpp-conformance/engine#DefaultCommandWait) | DefaultCommandWait is how long SendCommand waits for an early answer when Config sets none. |
| [`DefaultInterval`](https://pkg.go.dev/github.com/evcorehq/ocpp-conformance/engine#DefaultInterval) | DefaultInterval is the interval in seconds of a BootNotification answer that names none. |
| [`ErrConfig`](https://pkg.go.dev/github.com/evcorehq/ocpp-conformance/engine#ErrConfig) | ErrConfig means a Config field is missing or wrong. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp-conformance/engine).
This package is part of [`ocpp-conformance`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Config]: https://pkg.go.dev/github.com/evcorehq/ocpp-conformance/engine#Config
[DefaultCommandWait]: https://pkg.go.dev/github.com/evcorehq/ocpp-conformance/engine#DefaultCommandWait
[Target.SendCommand]: https://pkg.go.dev/github.com/evcorehq/ocpp-conformance/engine#Target.SendCommand
[control.ErrCSMSRefused]: https://pkg.go.dev/github.com/evcorehq/octane-adapters/control#ErrCSMSRefused
[control.ErrCSMSUnavailable]: https://pkg.go.dev/github.com/evcorehq/octane-adapters/control#ErrCSMSUnavailable
[control.ErrNotSupported]: https://pkg.go.dev/github.com/evcorehq/octane-adapters/control#ErrNotSupported
[control.ErrUnknownStation]: https://pkg.go.dev/github.com/evcorehq/octane-adapters/control#ErrUnknownStation
[control.Target]: https://pkg.go.dev/github.com/evcorehq/octane-adapters/control#Target
[http.DefaultClient]: https://pkg.go.dev/net/http#DefaultClient

# citrineosv1

```go
import "github.com/evcorehq/ocpp-conformance/citrineosv1"
```

Package citrineosv1 implements Octane's control contract for CitrineOS v1.5.1,
which speaks OCPP 2.0.1 only.

That version has an official OCPP 2.0.1 certificate. The rig runs it to check
what \`octane score\` says about certificates. The adapter of the current
CitrineOS is in github.com/evcorehq/octane-adapters.

[Target] does each operator step with the REST API of CitrineOS:

- password: POST /data/configuration/password
- organizationName: PUT /data/monitoring/variableAttribute
- BootNotification answer: PUT /data/configuration/boot
- id token: PUT /data/evdriver/authorization
- command: POST /ocpp/\<module>/\<action>

CitrineOS v1.5.1 has no API that creates a station. Target adds it to the
database of the rig, through the schema API of a Hasura engine. So this package
is for a test database only.

## Example

Serve the control contract for CitrineOS v1.5.1. A program passes the Target to
control.Run. This version speaks OCPP 2.0.1 only, so it has no QR code of OCPP
2.1 to scan, and the contract answers 501 there.

```go
package main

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
func main() {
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
}
```

Output:

```text
501 true
```

## Config

| Field | Type | What it holds |
| --- | --- | --- |
| `HTTPClient` | `*http.Client` | HTTPClient sends the requests. |
| `APIURL` | `string` | APIURL is the REST API, for example <http://citrine:8080>. |
| `SchemaURL` | `string` | SchemaURL is the schema API of Hasura, for example <http://graphql-engine:8080/v2/query>. |

## Reference

| Name | What it is |
| --- | --- |
| [`Config`](https://pkg.go.dev/github.com/evcorehq/ocpp-conformance/citrineosv1#Config) | Config holds the addresses of CitrineOS. |
| [`Target`](https://pkg.go.dev/github.com/evcorehq/ocpp-conformance/citrineosv1#Target) | Target implements control.Target for CitrineOS v1.5.1. |
| [`New`](https://pkg.go.dev/github.com/evcorehq/ocpp-conformance/citrineosv1#New) | New returns a Target for cfg. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp-conformance/citrineosv1).
This package is part of [`ocpp-conformance`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Target]: https://pkg.go.dev/github.com/evcorehq/ocpp-conformance/citrineosv1#Target

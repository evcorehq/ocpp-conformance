# engine-adapter

```sh
go install github.com/evcorehq/ocpp-conformance/cmd/engine-adapter@latest
```

Command engine-adapter serves the Octane control contract for the evcore OCPP
engine, through the public APIs of the engine and of the reference CSMS (package
engine lists which).

It reads its settings from the environment:

- CONTROL_LISTEN_ADDRESS: the address of the contract. Default ":8100".
- CONTROL_TOKEN: the bearer token that callers must send. Default empty: no
  token.
- REFERENCE_CSMS_URL: the HTTP API of the reference CSMS (token API and operator
  commands). Default "<http://reference-csms:8081>".
- ENGINE_API_ADDRESS: the API of the engine's core (gRPC, no TLS), for the
  Administration API. Default "core:8080".
- ENGINE_API_TOKEN: the token of that API, the core's OCPP_API_TOKEN.
- WEB_PAYMENT_SECRET: the shared secret of the QR codes of OCPP 2.1, the
  reference CSMS's OCPP_WEB_PAYMENT_SECRET. Default empty: the adapter scans no
  QR code.

It logs one line per request with log/slog, and stops on SIGINT or SIGTERM.

This package is part of [`ocpp-conformance`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

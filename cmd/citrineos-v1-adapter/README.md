# citrineos-v1-adapter

```sh
go install github.com/evcorehq/ocpp-conformance/cmd/citrineos-v1-adapter@latest
```

Command citrineos-v1-adapter serves the Octane control contract for CitrineOS
v1.5.1 (package citrineosv1).

It reads its settings from the environment:

- CONTROL_LISTEN_ADDRESS: the address of the contract. Default ":8100".
- CONTROL_TOKEN: the bearer token that callers must send. Default empty: no
  token.
- CITRINEOS_API_URL: the CitrineOS REST API. Default "<http://citrine:8080>".
- HASURA_SCHEMA_URL: the schema API of the Hasura engine. Default
  "<http://graphql-engine:8080/v2/query>".

It logs one line per request with log/slog, and stops on SIGINT or SIGTERM.

This package is part of [`ocpp-conformance`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

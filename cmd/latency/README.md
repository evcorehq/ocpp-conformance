# latency

```sh
go install github.com/evcorehq/ocpp-conformance/cmd/latency@latest
```

Command latency forwards TCP connections to a CSMS and delays what the station
sends, as a mobile network does.

In the rig, a station and its CSMS run on one machine, so a message arrives less
than a millisecond after the handshake. No real station is that fast. A CSMS
that is not ready yet can lose that message, and then a story measures the speed
of the rig and not the CSMS.

It reads its settings from the environment:

- LATENCY_ROUTES: the routes, separated by spaces. A route is the address to
  listen on, "=", and the address of the CSMS. Example: ":8081=citrine:8081
  :8082=citrine:8082". Required.
- LATENCY_DELAY: the delay, as a Go duration. Default "100ms".

It reads no message, so it forwards TLS too. The program stops on SIGINT or
SIGTERM.

This package is part of [`ocpp-conformance`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

# The engine target

This target starts the evcore OCPP engine as an operator runs it: the
gateway, the core, [`tcsms`](https://github.com/evcorehq/tcsms) as the CSMS,
PostgreSQL 19 and a Valkey queue.

> **State:** the gateway, the core and tcsms are pinned
> at merged commits. The control adapter does every operation of the control
> contract, for stations of OCPP 1.6, 2.0.1 and 2.1.

## Services

| Service | Repository | What it does |
| --- | --- | --- |
| `database` | `postgres:19` | The database of the core and of `tcsms` (engine ADR 0027). The gateway has none |
| `queue` | `valkey/valkey:9` | The queue between the gateways and the core (engine ADR 0043) |
| `gateway` | [evcorehq/ocppgateway](https://github.com/evcorehq/ocppgateway) | Holds the station sockets on port 9000 and moves their frames to the core, unread |
| `gateway-tls` | The same | A second gateway node, with TLS on port 9443: one gateway serves one port. It holds an RSA and an ECDSA certificate from [make-certificates.sh](../make-certificates.sh). It refuses a station certificate that the revocation list of that script holds |
| `core` | [evcorehq/ocpp](https://github.com/evcorehq/ocpp) | The core program: runs the migrations, serves the gateway contract and the APIs for the CSMS. It opens no WebSocket |
| `tcsms` | [evcorehq/tcsms](https://github.com/evcorehq/tcsms) | The token table and the Decider that the core asks. Its tables live in the schema `tcsms`. Its operator API (tokens, commands and payments) listens on port 8081 and its Deciders (gRPC) on port 8082. The core's `OCPP_DECIDER_ADDRESS` points at it |
| `control-adapter` | This repository, `cmd/engine-adapter` | Octane's control contract (Octane ADR 0021), version 1, on port 8100 |
| `lab` | [evcorehq/octaneadapters](https://github.com/evcorehq/octaneadapters), `cmd/lab` | [The lab](../README.md#the-lab): a contract certificate provider, its OCSP responder, and a log server |

| Port on the host | What it is |
| --- | --- |
| 9000 | OCPP-J WebSocket of the gateway, security profiles 0 and 1 |
| 9443 | OCPP-J WebSocket with TLS, security profiles 2 and 3 |
| 8080 | The API of the core, on this host only: gRPC, REST and MCP. Each request needs the test token of [compose.yaml](compose.yaml) (engine ADR 0034) |
| 8081 | `tcsms`, on this host only: a station in a story reads the receipt of a payment there |
| 8100 | The control adapter |
| 8110, 8111 | The lab |

## The control adapter

`cmd/engine-adapter` serves the control contract through public APIs
only; the engine and tcsms carry no code for tests. The
[package documentation](../../engine/doc.go) lists the API behind each
operation.

| Operation | API | State |
| --- | --- | --- |
| Provision an id token | tcsms token API, `PUT /tokens/{id}` | Works for a status and a `parentIdTag`. An `expiryDate` gets `501 not_supported`: the token table stores none. The account of a driver (OCPP 2.1) goes along |
| Register a station | Engine Administration API: `CreateStation`, or `SetAuthorizationKey`, `SetCertificateSubject` and `SetSecurityProfile` for a station that exists | Works for security profiles 0 to 3. The password is an `authorization_key` in OCPP 1.6 and a `basic_auth_password` in OCPP 2.x |
| Set the BootNotification answer | tcsms, `PUT /stations/{id}/boot-notification` | Works. An answer without an interval gets 60 seconds |
| Send a command | tcsms operator commands, `POST /stations/{id}/commands/{action}`, which call the Command API of the version of the station | Works. The adapter answers `202` once no early refusal came within 2 seconds, and the request finishes in the background: the station answers the CALL only after the control call returns. An unknown action gets `501 not_supported`; an unknown route gets `503 csms_unavailable`, so a wrong pin fails instead of skipping stories |
| Limit a transaction, provide charging profiles, pay | tcsms, `PUT /stations/{id}/transaction-limit`, `PUT /stations/{id}/charging-profiles` and `POST /stations/{id}/payments` | Works for OCPP 2.1 |
| Scan a QR code | The payment page of tcsms, `/pay/{station}/{evse}/{password}/{version}` | Works for OCPP 2.1. The adapter opens the page and pushes its button, as the phone of a driver does. It makes the one-time password with `WEB_PAYMENT_SECRET` |

The gateways run with the fixed node ids `rig-gateway-1` and
`rig-gateway-2` (`OCPP_GATEWAY_ID`), so they keep their ids when their
containers restart
(engine ADR 0028).

## Which code runs

Compose builds each program from its repository, at the commit that
[compose.yaml](compose.yaml) pins. To run other code, set the ref of that
repository: a branch, a tag, a commit or a pull request.

| Variable | Repository |
| --- | --- |
| `RIG_OCPP_REF` | evcorehq/ocpp |
| `RIG_OCPP_GATEWAY_REF` | evcorehq/ocppgateway |
| `RIG_TCSMS_REF` | evcorehq/tcsms |

```sh
make rig-engine                                    # the pinned commits
RIG_OCPP_GATEWAY_REF=refs/pull/9/head make rig-engine  # an open pull request
```

The pins are a release. So once a week, and before each release of the engine,
the workflow `Rig engine` runs all stories against `main`, one job for each OCPP
version. To start that by hand:

```sh
gh workflow run rig-engine.yml -f all=true -f ocpp_ref=main -f ocpp_gateway_ref=main
```

To move a pin, change the commit in `compose.yaml`, run `make rig-engine`
and open a pull request with the new report.

## The core-restart test

`TestEngineKeepsSocketWhileCoreRestarts` (in
[core_restart_e2e_test.go](../core_restart_e2e_test.go)) checks that a station
keeps its socket while the core is down (engine ADR 0030). Octane runs
`station_heartbeat_after_idle`: the station boots, idles for a minute on its
open connection, then sends a Heartbeat. Fifty seconds after the gateway opens
port 9000, the test stops the core. After 20 seconds it checks the queue for a
frame of the station, and starts the core once one is there. The test fails when
no frame came within 27 seconds: then no CALL was held, and a passing story
would prove nothing. The story passes only if the socket stayed open and that
Heartbeat got its answer once the core was back. The outage stays under the 30
seconds after which the gateway closes the socket.

## The session-state test

`TestEngineKeepsSessionState` (in
[session_state_e2e_test.go](../session_state_e2e_test.go)) checks that the
core keeps all its state in PostgreSQL (engine ADR 0012). Octane runs a full
charging session: boot, status, authorize, start, meter values and stop. The
test then restarts the core and reads the Charge Point and its transactions
through the REST form of the Data API.

## Run it

```sh
make rig-engine                      # run the stories, store the report
make test-e2e E2E_RUN=TestEngineStoriesPass   # the same, and check the report
make test-e2e E2E_RUN=TestEngineKeepsSocketWhileCoreRestarts  # the core-restart test
make test-e2e E2E_RUN=TestEngineKeepsSessionState  # the session-state test
make rig-up RIG_TARGET=engine        # start the target and leave it running
make rig-down RIG_TARGET=engine      # stop it and remove its data
```

[target.env](target.env) sets the defaults of `rig/run.sh` for this
target: the OCPP-J endpoints `ws://localhost:9000` and
`wss://localhost:9443`, and the control adapter `http://localhost:8100`.
Every run starts from an empty database: the compose file has no volumes.

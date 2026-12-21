# The engine target

This target starts the evcore OCPP engine as an operator runs it: the
gateway, the core, the reference CSMS and PostgreSQL 19.

> **State (M1):** the target starts, but the engine does not pass the
> stories yet. The gateway, the core and the reference CSMS are built in
> M1. The control adapter provisions id tokens and sends commands;
> registering a station and the BootNotification answer still answer
> `501 not_supported`.
> The pinned reference CSMS does not serve the Decider yet, so the core
> sends the spec fallback of each message (engine ADR 0017) until it does.

## Services

| Service | Repository | What it does |
| --- | --- | --- |
| `database` | `postgres:19` | The one database of the engine (engine ADR 0027). It also carries the queue between the gateway and the core (engine ADR 0011) |
| `gateway` | [evcorehq/ocpp-gateway](https://github.com/evcorehq/ocpp-gateway) | Holds the station sockets on port 9000 and moves their frames to the core, unread |
| `core` | [evcorehq/ocpp](https://github.com/evcorehq/ocpp) | The core program: runs the migrations, serves the gateway contract and the APIs for the CSMS. It opens no WebSocket |
| `reference-csms` | [evcorehq/reference-csms](https://github.com/evcorehq/reference-csms) | The token table and the Decider that the core asks. Its tables live in the schema `reference_csms`. Its token API listens on port 8081 and its 1.6 Decider (gRPC) on port 8082, inside the rig network. The core's `OCPP_DECIDER_ADDRESS` points at it |
| `control-adapter` | This repository, `cmd/engine-adapter` | Octane's control contract (Octane ADR 0021), version 1, on port 8100 |

| Port on the host | What it is |
| --- | --- |
| 9000 | OCPP-J WebSocket of the gateway, security profile 0 |
| 8100 | The control adapter |

## The control adapter

`cmd/engine-adapter` serves the control contract through public APIs
only; the engine and the reference CSMS carry no code for tests. The
[package documentation](../../engine/doc.go) lists the API behind each
operation.

| Operation | API | State |
| --- | --- | --- |
| Provision an id token | Reference CSMS token API, `PUT /tokens/{id}` | Works for a status alone. An `expiryDate` or a `parentIdTag` gets `501 not_supported`: the token table stores a status only |
| Register a station | Engine API | `501 not_supported` until the engine has one |
| Set the BootNotification answer | Reference CSMS | `501 not_supported` until the reference CSMS has one |
| Send a command | Reference CSMS operator commands, `POST /stations/{id}/commands/{action}`, which call the engine's 1.6 Command API | Works. The adapter answers `202` once no early refusal came within 2 seconds, and the request finishes in the background: the station answers the CALL only after the control call returns. An unknown action gets `501 not_supported`; an unknown route gets `503 csms_unavailable`, so a wrong pin fails instead of skipping stories |

The gateway runs with the fixed node id `rig-gateway-1`
(`OCPP_GATEWAY_ID`), so it keeps its id when its container restarts
(engine ADR 0028).

## Which code runs

Compose builds each program from its repository, at the commit that
[compose.yaml](compose.yaml) pins. To run other code, set the ref of that
repository: a branch, a tag, a commit or a pull request.

| Variable | Repository |
| --- | --- |
| `RIG_OCPP_REF` | evcorehq/ocpp |
| `RIG_OCPP_GATEWAY_REF` | evcorehq/ocpp-gateway |
| `RIG_REFERENCE_CSMS_REF` | evcorehq/reference-csms |

```sh
make rig-engine                                    # the pinned commits
RIG_OCPP_GATEWAY_REF=refs/pull/9/head make rig-engine  # an open pull request
```

To move a pin, change the commit in `compose.yaml`, run `make rig-engine`
and open a pull request with the new report.

## The core-restart test

`TestEngineKeepsSocketWhileCoreRestarts` (in
[core_restart_e2e_test.go](../core_restart_e2e_test.go)) checks that a
station keeps its socket while the core is down (engine ADR 0030). Octane
runs `station_heartbeat_after_idle`: the station boots, idles for a
minute on its open connection, then sends a Heartbeat. Fifty seconds
after the gateway opens port 9000, the test stops the core. After 20
seconds it checks the `queue_message` table for a frame of the station
published since the stop, and starts the core once one is there. The test
fails when no frame came within 27 seconds: then no CALL was held, and a
passing story would prove nothing. The story passes only if the socket
stayed open and that Heartbeat got its answer once the core was back. The
outage stays under the 30 seconds after which the gateway closes the
socket.

## Run it

```sh
make rig-engine                      # run the stories, store the report
make test-e2e E2E_RUN=TestEngineStoriesPass   # the same, and check the report
make test-e2e E2E_RUN=TestEngineKeepsSocketWhileCoreRestarts  # the core-restart test
make rig-up RIG_TARGET=engine        # start the target and leave it running
make rig-down RIG_TARGET=engine      # stop it and remove its data
```

[target.env](target.env) sets the defaults of `rig/run.sh` for this
target: the OCPP-J endpoint `ws://localhost:9000`, the control adapter
`http://localhost:8100`, and `RIG_CONTROL_ALLOW_NOT_SUPPORTED=1`, so the
smoke check passes while the adapter answers 501 for some operations.
Every run starts from an empty database: the compose file has no volumes.

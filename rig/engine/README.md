# The engine target

This target starts the evcore OCPP engine as an operator runs it: the
gateway, the core, the reference CSMS and PostgreSQL 19.

> **State (M1):** the target starts, but the engine does not pass the
> stories yet. The gateway, the core and the reference CSMS are built in
> M1. The engine's control adapter comes with the 1.6 Command API.

## Services

| Service | Repository | What it does |
| --- | --- | --- |
| `database` | `postgres:19` | The one database of the engine (engine ADR 0027). It also carries the queue between the gateway and the core (engine ADR 0011) |
| `gateway` | [evcorehq/ocpp-gateway](https://github.com/evcorehq/ocpp-gateway) | Holds the station sockets on port 9000 and moves their frames to the core, unread |
| `core` | [evcorehq/ocpp](https://github.com/evcorehq/ocpp) | The core program: runs the migrations, serves the gateway contract and the APIs for the CSMS. It opens no WebSocket |
| `reference-csms` | [evcorehq/reference-csms](https://github.com/evcorehq/reference-csms) | The token table and the Decider that the core asks. Its tables live in the schema `reference_csms` |

| Port on the host | What it is |
| --- | --- |
| 9000 | OCPP-J WebSocket of the gateway, security profile 0 |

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

## Run it

```sh
make rig-engine                      # run the stories, store the report
make test-e2e E2E_RUN=TestEngineStoriesPass   # the same, and check the report
make rig-up RIG_TARGET=engine        # start the target and leave it running
make rig-down RIG_TARGET=engine      # stop it and remove its data
```

[target.env](target.env) sets the defaults of `rig/run.sh` for this
target: the OCPP-J endpoint `ws://localhost:9000`. Every run starts from
an empty database: the compose file has no volumes.

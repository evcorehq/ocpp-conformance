# The rig

The rig starts one target CSMS, runs Octane stories against it over the
OCPP-J wire, and stores the run report in `results/<target>/`.

## Targets

| Target | Folder | State |
| --- | --- | --- |
| CitrineOS v2.1.0 | [citrineos-v2.1.0/](citrineos-v2.1.0/) | Runs |
| The engine: gateway, core, reference CSMS and PostgreSQL 19 | [engine/](engine/) | Runs |

Each target has one compose file. The CitrineOS images are the ones that
[evcorehq/CitrineOS-Server](https://github.com/evcorehq/CitrineOS-Server)
pins in `docker-compose.pin.yml`. The rig never changes CitrineOS code.

## Run it

Requirements: Docker with Docker Compose v2, Go, Git and OpenSSL.

```sh
make test-e2e        # the end-to-end tests: every target, report checked
make rig-citrineos   # the CitrineOS v2.1.0 run alone
make rig-engine      # the engine run alone
```

The rig runs are the end-to-end tests of
[docs/testing.md](../docs/testing.md). `make test-e2e` runs
[rig_e2e_test.go](rig_e2e_test.go) (build tag `e2e`): one test per
target, which runs [run.sh](run.sh) and then checks that the new report
holds only passed stories. `E2E_RUN` picks one test, such as
`make test-e2e E2E_RUN=TestEngineStoriesPass`. Plain `go test ./...` never
runs them.

Every command runs [run.sh](run.sh) for one target, which:

1. builds Octane at the commit in [octane.commit](octane.commit);
2. makes the TLS files of the run
   ([make-certificates.sh](make-certificates.sh)) in `.cache/rig/tls/`,
   builds the control adapter, starts the target, waits until every
   service is healthy and until the target's OCPP-J endpoint accepts
   connections;
3. checks that the control adapter answers the control contract
   ([smoke-control.sh](smoke-control.sh)), and gets the values of the run
   from the lab;
4. runs the stories against the target's OCPP-J endpoint, with the
   control adapter as Octane's `--control-endpoint` when the target has
   one, so the stories' operator steps reach the CSMS;
5. stores the report in `results/<target>/<run id>/`
   (`octane.json` and `output.xml`);
6. saves the target's logs in `.cache/rig/<target>/logs/` and
   stops the target.

The command exits with Octane's exit code: 0 when every story passes.

| Setting | Default | What it does |
| --- | --- | --- |
| `RIG_STORIES` | the boot story of each OCPP version, with its prerequisite | Story files, relative to the Octane checkout |
| `RIG_ENDPOINT` | `ws://localhost:8081` | OCPP-J endpoint of the target |
| `RIG_BASIC_AUTH_ENDPOINT` | `RIG_ENDPOINT` | OCPP-J endpoint for security profile 1 |
| `RIG_TLS_ENDPOINT` | none | OCPP-J endpoint with TLS, for security profile 2. Without it, Octane skips the stories that need it |
| `RIG_CLIENT_CERTIFICATE_ENDPOINT` | `RIG_TLS_ENDPOINT` | OCPP-J endpoint with TLS, for security profile 3 |
| `RIG_TLS_ECDSA_ENDPOINT` | `RIG_TLS_ENDPOINT` | The endpoint for security profile 2 with an ECDSA certificate, when the target has one address for each certificate |
| `RIG_CLIENT_CERTIFICATE_ECDSA_ENDPOINT` | `RIG_CLIENT_CERTIFICATE_ENDPOINT`, or `RIG_TLS_ECDSA_ENDPOINT` without it | The same for security profile 3 |
| `OCTANE_STATION_PASSWORD` | a new one for each run | Password of the stations for security profiles 1 and 2, in hexadecimal form. CitrineOS needs one whose bytes are printable ASCII |
| `RIG_CONTROL` | `http://localhost:8100` | Control adapter endpoint |
| `RIG_LAB` | `http://localhost:8110` | Endpoint of the lab |
| `RIG_VAT_NUMBER` | `IE6388047V` | The VAT number that the CSMS must accept. CitrineOS asks the VAT service of the European Union, so it is the public number of a real company |
| `RIG_KEEP_UP` | `0` | `1` leaves the target running after the run |
| `RIG_CONTROL_ALLOW_NOT_SUPPORTED` | `0` | `1` lets the smoke check pass a `501 not_supported` answer of the control adapter |
| `OCTANE_REPO` | `https://github.com/evcorehq/octane` | Where Octane is cloned from |

A target may hold a `target.env` file with its own defaults for these
settings, such as its endpoints. A
value in the environment wins. The file holds plain `KEY=value` lines and
`#` comments; quotes stay part of the value. When the endpoint does not
accept connections within 60 seconds, the run fails before any story.

To keep a target running while you work on it:

```sh
make rig-up                     # start CitrineOS v2.1.0
make rig-down                   # stop it and remove its data
make rig-up RIG_TARGET=engine   # the same for the engine
```

## The lab

Some stories of OCPP 2.1 need more than a station and a CSMS. Each target
runs the program `lab` of
[octane-adapters](https://github.com/evcorehq/octane-adapters/blob/main/docs/lab.md)
next to it, at the version in `go.mod`. It plays the other parties:

| Port | What it is |
| --- | --- |
| 8110 | The contract certificate provider, with the API of the Hubject Plug&Charge ecosystem. `/ocsp`: the OCSP responder of two contract certificates, one valid and one revoked. `/logs/`: a log server with a user and a password. `/values.json`: the certificates and the locations of this run |
| 8111 | The log server with TLS |

`run.sh` gives `/values.json` to Octane with `--values-file`. The certificates
stand below the V2G root of [make-certificates.sh](make-certificates.sh).

## The CitrineOS v2.1.0 target

| Port | What it is |
| --- | --- |
| 8080 | CitrineOS REST API |
| 8081 | OCPP-J WebSocket, security profile 0 |
| 8082 | OCPP-J WebSocket, security profile 1 |
| 8443 | OCPP-J WebSocket with TLS, security profile 2 |
| 8444 | The same, security profile 3 |
| 8445, 8446 | The same as 8443 and 8444, with an ECDSA certificate |
| 8090 | CitrineOS GraphQL API (the Hasura engine that ships with CitrineOS) |
| 8100 | The control adapter: Octane's control contract, version 1 |
| 8110, 8111 | [The lab](#the-lab) |

CitrineOS v2.1.0 accepts unknown stations on port 8081 and answers their
BootNotification with `Accepted` (its defaults: `allowUnknownChargingStations`
in `websocket-servers.json`, and `ocpp.unknownChargerStatus`). So the
default stories need no control adapter and no seed data.

[octane.yml](octane.yml) sets every parameter that Octane's OCPP 1.6
stories declare, so any of them can run through the rig.

The control adapter comes from
[octane-adapters](https://github.com/evcorehq/octane-adapters), at the version
in `go.mod`. It serves Octane's control contract (Octane ADR 0021) for the
stories that need an operator step. It uses only CitrineOS's public APIs: the
REST API and the GraphQL API. The
[package documentation](https://github.com/evcorehq/octane-adapters/blob/main/citrineos/doc.go)
lists the CitrineOS call behind each contract operation.

CitrineOS v2.1.0 has no OCPP 1.6 REST endpoint for ReserveNow,
CancelReservation, InstallCertificate, DeleteCertificate, GetLog,
ExtendedTriggerMessage and CertificateSigned. For these commands the adapter
answers `501 not_supported`, so a story that needs them cannot pass against
this target.

The TLS files in the CitrineOS image are for another host name and have
expired, so the rig mounts its own over them. CitrineOS takes one
certificate for a port, and the four required cipher suites need an RSA and an
ECDSA certificate. So the rig gives it two ports for each security profile with
TLS. [websocket-servers.json](citrineos-v2.1.0/websocket-servers.json) is the
file of the image with these two ports added. An intermediate CA of the
rig signed the certificates, and CitrineOS signs the certificates of the stations
with the key of that CA. The lab signs the V2G certificates of the stations, and
gives CitrineOS the contract certificates for an EV.

Every run starts from an empty database: the compose file has no volumes.

## The CitrineOS v1.5.1 target

This version has an official certificate for OCPP 2.0.1 Core and Advanced
Security (OCA.0201.0053.CSMS, 12 December 2024). The rig runs it to check what
`octane score` says about certificates. It is no baseline for the engine.

```sh
rig/run.sh citrineos-v1.5.1
```

It has the ports of the v2.1.0 target and speaks OCPP 2.0.1 only. Its REST API
cannot create a station, so the control adapter adds the station to the database
through a Hasura engine of the rig. Stories of other OCPP versions, and those that
need the lab, are skipped.

This version refuses an `eventId` that a station has used before, also after the
station started again. The control adapter therefore removes the old events of a
station when a story registers it.

It also loses the answer to a message that arrives before it has subscribed to
its message broker, some milliseconds after the handshake. On one machine that
hits the first BootNotification of many stories. The stations therefore reach
CitrineOS through a proxy (`cmd/latency`) that delays what they send by 100 ms,
as a mobile network does.

On 26 December 2026 Octane proved each mandatory case of the Core certificate, and
three of the four of Advanced Security. TC_A_04 and TC_A_07 need a second port,
because CitrineOS takes one certificate for each port (D-005 in
[discrepancies.md](../discrepancies.md)).

The fourth is TC_A_08, a station with an invalid certificate. The test case names
three kinds: an unknown certificate, an expired one, and one whose commonName is
not the serial number of the station. This version refuses the first two and
accepts the third. Its source has no check of the commonName, which A00.FR.405
wants. The test case can run with each kind, but the certificate does not say
which kinds the laboratory used. CitrineOS v2.1.0 refuses all three.

## In CI

The workflow
[rig-citrineos.yml](../.github/workflows/rig-citrineos.yml) tests the
control adapter (`go test -race`) and runs the end-to-end tests
(`make test-e2e`). It runs by hand
(`workflow_dispatch`), every Monday at 05:00 UTC, and on pull requests
that change the rig or the adapter. It uploads the report and the logs as
the artifact `rig-citrineos-v2.1.0`. A recorded result is added to
`results/citrineos-v2.1.0/` by pull request.

## The M0 story

M0 needs one Octane story to pass through this rig: `boot_sequence_accepted`
(test case TC_001 in [certification.md](../certification.md)). It runs after
its prerequisite `station_connection_established`. `rig/run.sh` prints the
report at the end, so the CI log holds the whole verdict.

## Update Octane

1. Put the new Octane commit in [octane.commit](octane.commit).
2. Run `make rig-citrineos`.
3. Open a pull request with the new commit and the new report.

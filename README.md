# ocpp-conformance

[![CI](https://github.com/evcorehq/ocpp-conformance/actions/workflows/ci.yml/badge.svg)](https://github.com/evcorehq/ocpp-conformance/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/evcorehq/ocpp-conformance.svg)](https://pkg.go.dev/github.com/evcorehq/ocpp-conformance)
[![Go version](https://img.shields.io/github/go-mod/go-version/evcorehq/ocpp-conformance?logo=go)](#requirements)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

`ocpp-conformance` holds the conformance kit of the evcore OCPP engine: the
test rig, the control adapter of the engine, the certification map and the
discrepancy log.

> **Status:** in development, before v1.0.0. The API can change in any
> commit. Other repositories pin this module by commit until v1.0.0.
> [CHANGELOG.md](CHANGELOG.md) lists each change.

## Overview

This repository checks a Central System (CSMS) against the OCPP spec. The
test tool is [Octane](https://github.com/evcorehq/octane): its stories drive
a simulated Charging Station over OCPP-J. CitrineOS is the behaviour
baseline. The same stories run against CitrineOS and against the engine, and
the results are compared.

Some certification test cases need an operator step, such as provisioning
an id token or asking the CSMS to send a command. A control adapter does
that step through the public API of one CSMS, so no CSMS carries test-only
code. The adapter of the engine is here. The one of CitrineOS, and the Go
package behind both, come from
[octaneadapters](https://github.com/evcorehq/octaneadapters).

| It does | It never does |
| --- | --- |
| Starts each target with its control adapter (the rig) | Change CitrineOS code: a gap goes into the discrepancy log |
| Records the CitrineOS result of each story, per CitrineOS version | Hold OCPP logic: that belongs to the engine pieces |
| Maps each certification test case id to the story that covers it | Copy a test case title or text: the documents belong to the Open Charge Alliance |
| Logs every place where a target breaks the spec | Hold stories: they live in Octane |

## What is here

| Path | What it holds |
| --- | --- |
| [certification.md](certification.md) | The certification map: each OCPP 1.6 certification test case id for a Central System, its profile, the Octane story that covers it, and its result against CitrineOS and against the engine |
| [certification-ocpp-2.0.1.md](certification-ocpp-2.0.1.md) | The certification map of OCPP 2.0.1: Core, Advanced Security and Smart Charging |
| [certification-ocpp-2.1.md](certification-ocpp-2.1.md) | The certification map of OCPP 2.1: all six profiles |
| [pics-ocpp-1.6.md](pics-ocpp-1.6.md) | The draft PICS for the full OCPP 1.6 certificate: what the engine claims, with its evidence |
| [pics-ocpp-2.0.1.md](pics-ocpp-2.0.1.md) | The draft PICS for OCPP 2.0.1 Core, Advanced Security and Smart Charging |
| [pics-ocpp-2.1.md](pics-ocpp-2.1.md) | The draft PICS for OCPP 2.1, with all six profiles |
| [discrepancies.md](discrepancies.md) | The discrepancy log, and the rule that tells a simple discrepancy from a complex one |
| [rig/](rig/README.md) | The rig: one compose file per target, and the script that runs Octane stories against a target |
| [engine/](engine/doc.go) | The engine target of the control contract, through the public APIs of the engine and of tcsms |
| [cmd/engine-adapter/](cmd/engine-adapter/main.go) | The control adapter program for the engine; the rig runs it next to the engine |
| [citrineosv1/](citrineosv1/doc.go) | The control target for CitrineOS v1.5.1, the version with an official certificate. It writes to the test database of the rig |
| [cmd/citrineos-v1-adapter/](cmd/citrineos-v1-adapter/main.go) | The control adapter program for that version |
| [cmd/latency/](cmd/latency/main.go) | A proxy that gives stations the latency of a mobile network; the rig runs it before CitrineOS v1.5.1 |
| [strict/](docs/strict.md) | The strictness suite: one Go test for each rule of the spec, against the real core and gateway. The maintainer signs the stable ones |
| [results/](results/) | Recorded Octane run reports, one folder per target |

The engine passes every OCPP 1.6 certification case of a Central System
([certification.md](certification.md)), every case of the four profiles of OCPP
2.0.1 ([certification-ocpp-2.0.1.md](certification-ocpp-2.0.1.md)), and every
case of the six profiles of OCPP 2.1
([certification-ocpp-2.1.md](certification-ocpp-2.1.md)).

`ocpp-conformance` is one piece of the evcore OCPP engine. Every piece can be
used alone, by any project.

## Requirements

- Go 1.26 or later.

## Install

```sh
go get github.com/evcorehq/ocpp-conformance
```

## Usage

Run the end-to-end tests: the rig against CitrineOS v2.1.0 (needs Docker
and Go):

```sh
make test-e2e
```

This starts CitrineOS v2.1.0, runs Octane's `boot_sequence_accepted` story
against it, stores the report in `results/citrineos-v2.1.0/` and fails
unless every story passed. `make rig-citrineos` does the same run without
the Go test around it. The
[rig README](rig/README.md) has the detail. Read
[certification.md](certification.md) for the state of each test case.

To rate the CSMS from its reports, and to see how close it is to each
certificate, run `octane score` (Octane ADR 0034) with
[certificates.json](certificates.json):

```sh
octane score results/citrineos-v2.1.0/<run id> --certificates certificates.json
```

[results/README.md](results/README.md) has the scores of the engine and of
CitrineOS v2.1.0. "Ready" means that every mandatory case of the certificate
passed. It is no certificate: only the Open Charge Alliance gives one.

## Dependencies

The standard library comes first. This module uses only these outside
modules:

| Module | Why |
| --- | --- |
| [github.com/coder/websocket](https://pkg.go.dev/github.com/coder/websocket) | The websocket of the station in the strictness suite. The gateway of the engine uses it too |
| [github.com/evcorehq/octaneadapters](https://pkg.go.dev/github.com/evcorehq/octaneadapters) | The package that serves the control contract, the adapter of CitrineOS and the lab that the rig builds |
| [github.com/evcorehq/ocpp16types](https://pkg.go.dev/github.com/evcorehq/ocpp16types) | The OCPP 1.6 types: the control contract uses them |
| [github.com/evcorehq/ocppapi](https://pkg.go.dev/github.com/evcorehq/ocppapi) | The Administration API of the engine: the engine adapter registers the stations with it |
| [google.golang.org/grpc](https://pkg.go.dev/google.golang.org/grpc) | The client of that API, and the server of the CSMS in the strictness suite |
| [google.golang.org/protobuf](https://pkg.go.dev/google.golang.org/protobuf) | The messages of that CSMS: the strictness suite fills them from JSON |

## Documentation

- [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp-conformance): the
  API reference and the runnable examples.
- [docs/](docs/README.md): design notes and architecture decision records.
- [docs/testing.md](docs/testing.md): the testing policy: the test
  levels, what a change owes, and how to run each level.
- [AGENTS.md](AGENTS.md): the commands and rules for people and coding
  agents who change this repository.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). By opening a pull request you accept
the [Contributor License Agreement](CLA.md).

## License

[MIT](LICENSE), copyright Alexis Sánchez.

# AGENTS.md

This file is for people and coding agents who change `ocpp-conformance`. It
lists the tools you need, the commands to run and the rules of the project.
[CONTRIBUTING.md](CONTRIBUTING.md) explains the pull request process.

## What this repository is

`ocpp-conformance` holds the conformance kit of the evcore OCPP engine: the
test rig, the control adapter of the engine, the certification map and the
discrepancy log. It holds nothing else:

- Stories belong to [Octane](https://github.com/evcorehq/octane). A story
  derives from the spec and never names a test case id (Octane ADR 0014).
  Do not write a story here.
- The adapters of other CSMSs, and the package `control` that serves the control
  contract, belong to
  [octaneadapters](https://github.com/evcorehq/octaneadapters).
- OCPP logic belongs to the engine pieces, such as
  [ocpp16](https://github.com/evcorehq/ocpp16). Do not implement a spec
  rule here.
- CitrineOS code is never changed. When CitrineOS breaks the spec, log it in
  `discrepancies.md`.

Test case ids appear only in `certification.md`. No test case title or text
is copied anywhere: the test case documents belong to the Open Charge
Alliance.

## Terminology

The code uses the words of the OCPP spec. Reading the code should feel like
reading the spec.

| Spec term | Meaning |
| --- | --- |
| Test case | A certification test case, named by its id only, such as `TC_001` |
| Story | An Octane story, named by its id, such as `boot_sequence_accepted` |
| Target | A CSMS under test: CitrineOS or the engine |
| Control adapter | The program that does an operator step through the public API of one target |
| Rig | The compose file that starts one target with its control adapter |
| Discrepancy | A place where a target breaks the spec; simple or complex, by the rule in `discrepancies.md` |

## Prerequisites

- Go 1.26 or later (the minimum in `go.mod`).
- `make` and `git`.
- For `make lint`: [golangci-lint](https://golangci-lint.run/) v2.15.0, the
  version CI pins. It runs staticcheck, so staticcheck needs no install of
  its own.
- For `make lint-md`: [Node.js](https://nodejs.org/), for `npx`. The target
  runs markdownlint-cli at the version that CI pins.
- For `make format`: [gci](https://github.com/daixiang0/gci),
  [gofumpt](https://github.com/mvdan/gofumpt),
  [golines](https://github.com/segmentio/golines) and
  [ripgrep](https://github.com/BurntSushi/ripgrep) (`rg`).
- For `make test-e2e` and the rig targets: Docker with Docker Compose v2.
- For `make test-integration` and `make test-coverage`: Docker. The
  integration tests start PostgreSQL 16 with Testcontainers
  (docs/testing.md section 5).

`make api-diff`, `make release-check`, `make test-coverage` and
`make lint-levels` download their tools with `go run`.

## Commands

The `Makefile` is the same in every Go repository of the engine. This copy
adds `make test-e2e` and the rig targets.

| Command | What it does |
| --- | --- |
| `make build` | Compile every package, and every command under `./cmd` into `bin/` |
| `make test` | Coverage run of every level, then the fuzzers |
| `make check` | Lint, unit, functional and integration tests, and build: what CI checks |
| `make test-unit` | Unit tests only (`*_test.go`, `-tags=unit`) |
| `make test-functional` | Functional tests only (`*_functional_test.go`, `-tags=functional`) |
| `make test-integration` | Integration tests only (`*_integration_test.go`, `-tags=integration`), on PostgreSQL 16 in Docker |
| `make test-race` | Every level with the race detector |
| `make test-coverage` | Every level under `-race`, each package held to its floor (70%, `cmd/*` 50%) |
| `make test-coverage-html` | The coverage report, in `reports/coverage.html` |
| `make test-example` | The `Example` functions |
| `make test-fuzz` | Each fuzz target for `FUZZ_TIME` (default 5s) |
| `make test-bench` | Benchmarks, saved to `reports/bench.txt` |
| `make test-scripts` | The bats tests of the shell scripts (`scripts/*.bats`). Needs bats 1.13.0 |
| `make test-e2e` | The end-to-end tests (`*_e2e_test.go`, `-tags=e2e`): Octane stories against each rig target, in Docker. `E2E_RUN` picks one test |
| `make test-strict` | The strictness suite: single rules of the spec against the real core and gateway, in Docker ([docs/strict.md](docs/strict.md)). `MODULE_DIR` adds a changed library |
| `make lint` | golangci-lint, go vet (also with `GOARCH=386`) and the test-levels check. It fails on any finding |
| `make lint-levels` | The test-levels check alone (docs/testing.md section 4) |
| `make lint-md` | markdownlint on every Markdown file. It fails on any finding |
| `make readmes` | Write the README of each package inside the module from its Go comments and examples |
| `make lint-readmes` | Check that those READMEs are up to date |
| `make format` | Format the code |
| `make rig-citrineos` | The rig stories against CitrineOS v2.1.0, without the report check of `make test-e2e` |
| `make rig-engine` | The rig stories against the engine (gateway, core, tcsms, PostgreSQL 16), without the report check |
| `make rig-up`, `make rig-down` | Start the `RIG_TARGET` target (default `citrineos-v2.1.0`, or `engine`) and leave it running; stop it and remove its data |
| `make api-diff` | Exported API changes compared with `origin/main` |
| `make release-check` | Exported API changes since the latest release, and the suggested next version |

## Rules

- **Stable rules are locked.** Never edit, skip, rename or delete a file that
  `strict/stable.lock` names, never change the lock, and never run
  `scripts/strict.sh sign` or `remove`. When a stable rule fails, correct the
  engine. If the rule looks wrong, stop and show the
  maintainer the text of the spec ([docs/strict.md](docs/strict.md)).
- **Tests follow [docs/testing.md](docs/testing.md).** Each test file has
  one level, set by its name and build constraint; a change adds the tests
  its section 3 asks for.
- **Spec first.** Every OCPP rule cites its section, table, requirement id
  or errata item. When the code and the spec differ, the spec wins. The spec
  source is the repository `aasanchez/ocpp.md` (`OCPP16.md`, `OCPP201.md`,
  `OCPP21.md`).
- **Tie-breaker.** When the spec is not conclusive, follow EVerest
  (libocpp) and cite it.
- **Standard library first.** An outside module comes in only when the plan
  lists it. Add it to `depguard` in `golangci.yml` and to the "Dependencies"
  table of the README, with its reason. Logging is `log/slog`. Tests use
  `testing` only: no testify.
- **One way imports.** Pieces import from the low pieces up to the two
  programs. No piece imports `ocppgateway` or `evcorehq/ocpp`.
- **Domain code is pure.** Domain packages import only the OCPP primitive
  libraries. They know no SQL, no gRPC, no queue and no websocket. Stores,
  queues and APIs are ports, with adapters in their own sub-packages.
- **Report, do not decide.** A library returns errors. It never panics, logs
  or exits. Only a `main` package under `./cmd` logs and exits.
- **Minimal API.** Export only what a caller needs. Weigh every new exported
  name.
- **Definition of done.** A change updates the tests, examples, godoc,
  `doc.go`, README and a line under `Unreleased` in `CHANGELOG.md`, in the
  same pull request.
- **Package READMEs.** `make readmes` writes the README of every package
  below the module root. Change the package comment or the example, not the
  README.
- **Open points.** When the plan leaves a point open that changes an API,
  stored data or a certification result, write your reading as "Proposal"
  in the ADR or pull request. Do not settle it alone.
- **Generated code.** Files from sqlc or buf are generated: change the
  `.sql` or `.proto` source and generate them again. Do not edit them by
  hand. golangci-lint skips them.
- **Branches** follow [Conventional Branch](https://conventionalbranch.org/):
  `feature/`, `bugfix/`, `hotfix/`, `release/` or `chore/`, then a short
  description in lower case with hyphens.
- **Commits** follow [Conventional Commits](https://www.conventionalcommits.org/).
  Mark a breaking change with `type!:` or a `BREAKING CHANGE:` footer.
- **No AI attribution** in commits, pull requests, issues, reviews or code
  comments.
- **Plain language** (ISO 24495-1) in docs, godoc and error text: lead with
  the point, short sentences, active voice.

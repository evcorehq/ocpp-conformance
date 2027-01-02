# Changelog

All notable changes to this project are listed in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
with the section names of Conventional Changelog. The project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### BREAKING CHANGES

- `tcsms` replaces `reference-csms`, which is archived. In package `engine`,
  `Config.TCSMSURL` replaces `Config.ReferenceCSMSURL`. The program
  `engine-adapter` reads `TCSMS_URL`, and the rig reads `RIG_TCSMS_REF`.
- `engine.Target.SendCommand` needs a tcsms with the shared Command API. It
  changes a request of OCPP 1.6 to the form of OCPP 2.1, which tcsms takes for a
  station of every version. The engine puts it back in the words of OCPP 1.6. A
  station that the engine does not know is `control.ErrCSMSRefused`, as one that
  is not connected.

### Features

- 4 more rules in `strict/`: a trigger of OCPP 2.0.1 and 2.1 from before the
  status Pending is free when the event that seemed to answer it was of
  another EVSE, also for an event that came in between. A third event still
  gets `SecurityError` (B02.FR.09).
  ([#82](https://github.com/evcorehq/ocpp-conformance/pull/82))
- 6 more rules in `strict/`: a pending station of OCPP 2.0.1 and 2.1 cannot
  answer the triggers of two EVSEs with events of one transaction, and the event
  of the other EVSE still gets its answer (B02.FR.09).
  ([#82](https://github.com/evcorehq/ocpp-conformance/pull/82))
- 4 more rules in `strict/`: a pending station of OCPP 2.0.1 and 2.1 cannot
  answer the trigger of one EVSE with an event of a transaction that the CSMS
  knows on another EVSE (B02.FR.09).
  ([#82](https://github.com/evcorehq/ocpp-conformance/pull/82))
- 4 more rules in `strict/`, for OCPP 2.0.1 and 2.1: the CSMS takes the new
  password of a station, also when the request sets another Variable that is
  named `BasicAuthPassword` (A01.FR.03).
  ([#82](https://github.com/evcorehq/ocpp-conformance/pull/82))
- 1 more rule in `strict/` for OCPP 2.1: an EV that asks for an energy transfer
  of ISO 15118-20 and gets no charging schedule gets `NoChargingProfile`, also
  without a controlMode (K18.FR.04).
  ([#82](https://github.com/evcorehq/ocpp-conformance/pull/82))
- 4 more rules in `strict/`: a pending station of OCPP 2.0.1 and 2.1 can send
  the event of a trigger again when it got no answer (E13.FR.02), also after
  other messages that the CSMS asked for (Part 2, E, section 1.3.2).
  ([#82](https://github.com/evcorehq/ocpp-conformance/pull/82))
- 2 more rules in `strict/`: a pending station of OCPP 2.0.1 and 2.1 cannot send
  the event of an EVSE that no trigger names, also after an event without its
  EVSE (B02.FR.09).
  ([#82](https://github.com/evcorehq/ocpp-conformance/pull/82))
- 2 more rules in `strict/`: a pending station of OCPP 2.0.1 and 2.1 can send
  every event that two triggers asked for, also when the events do not name their
  EVSE (B02.FR.02).
  ([#82](https://github.com/evcorehq/ocpp-conformance/pull/82))
- 1 more rule in `strict/` for OCPP 2.1: a station that stored a new password for
  itself and one for its network profile can connect with both, also when its
  answer got lost (A00.FR.207, B09.FR.18).
  ([#82](https://github.com/evcorehq/ocpp-conformance/pull/82))
- 2 more rules in `strict/` for OCPP 2.1: an EV that gets no charging schedule
  gets `Rejected` with ISO 15118-2 (K15.FR.04), and `NoChargingProfile` with ISO
  15118-20 (K19.FR.04).
  ([#82](https://github.com/evcorehq/ocpp-conformance/pull/82))
- 4 more rules in `strict/`, for OCPP 2.0.1 and 2.1: the CSMS takes WebSocket
  compression, and declines each offer that RFC 7692 forbids (Part 4, section 3).
  ([#82](https://github.com/evcorehq/ocpp-conformance/pull/82))
- 1 more rule in `strict/` for OCPP 2.1: the CSMS gives a text in other languages
  only together with the default language (I06.FR.02). The CSMS of the suite can
  now give a chosen answer to a TransactionEventRequest.
  ([#82](https://github.com/evcorehq/ocpp-conformance/pull/82))
- 4 more rules in `strict/` for the URL of a CSMS that an OCPP 2.0.1 or 2.1
  station gets: its port is a number, and it has only the characters of a URL
  (Part 4, section 3.1.1).
- 10 more rules in `strict/` for the names that an OCPP 2.0.1 or 2.1 station gets
  to connect with: its identity has only the allowed characters and is not empty
  (Part 4, section 3.1.1), and its preferred network is a network code (APNType).
- 6 more rules in `strict/` for the URL of a CSMS that an OCPP 2.0.1 or 2.1
  station gets: it names a host, and has the scheme `ws` or `wss` (Part 4, section
  3.1.1).
- 3 more rules in `strict/` for a charging schedule in local time of OCPP 2.1: it
  starts at the hour that the operator gave, with any offset (K01.FR.90).
- 43 more rules in `strict/` for the form of the values that the CSMS of OCPP
  1.6, 2.0.1 and 2.1 sends:
  - a language is an RFC 5646 tag, and the content of a message in the format URI
    is a URI;
  - a currency is an ISO 4217 code, a URL has a scheme, and a signature, a digest
    and an OCSP result are Base64;
  - a charging schedule has one kind of price schedule (K17.FR.19);
  - an answer of a person's program in a wrong form does not reach the station.
- 4 more rules in `strict/`: the CSMS of OCPP 2.0.1 and 2.1 reads an integer
  such as `1.0` in the message that it asked a pending station for (B02.FR.02).
  In JSON Schema draft 6, a number with a zero fraction is an integer.
- 6 more rules in `strict/` for a pending station of OCPP 2.0.1 and 2.1 that gets
  a trigger for TransactionEvent: it may send one event of each transaction
  (F06.FR.11), and no second one (B02.FR.09).
- The engine rig and the strictness suite set `OCPP_ALLOW_SECURITY_PROFILE_0`, so
  stations of OCPP 2.0.1 and 2.1 without security can still connect there.
  ([#79](https://github.com/evcorehq/ocpp-conformance/pull/79))
- 6 more rules in `strict/`, for a trigger that is older than a reboot into
  Pending (B02.FR.09). It allows nothing to an EVSE that answered it, also when
  a TransactionEvent names no EVSE. It still counts when the station did not
  answer it. The CSMS of the suite can now accept
  a station first, and answer Pending to its next boot.
  ([#82](https://github.com/evcorehq/ocpp-conformance/pull/82))
- 9 more rules in `strict/` for fields that the CSMS of OCPP 2.0.1 and 2.1 sends:
  the checksum of a firmware has 32 hexadecimal digits, and only a VoltVar curve
  has `reactivePowerParams`.
- 18 more rules in `strict/` for the certificates that the CSMS of OCPP 1.6, 2.0.1
  and 2.1 sends: they are PEM encoded (A00.FR.507). A PEM block that is no
  certificate does not go out, also when its lines are indented.
- 10 more rules in `strict/` for the location of a firmware and of a log: the CSMS
  sends a URI.
- 6 more rules in `strict/` for requests that the CSMS of OCPP 2.0.1 and 2.1 never
  sends: a firmware with only one of signature and certificate (L01.FR.09 and
  L01.FR.11), and a variable that is set twice (B05.FR.13).
- 17 more rules in `strict/`, for deviations that an audit found. A station
  that refuses a new password of a network profile keeps the older one
  (A01.FR.04). A trigger for one certificate does not let a pending station ask
  for another one (B02.FR.09). The engine never sends unsigned firmware
  (L01.FR.09 and L01.FR.11) or a DER control that the spec forbids (R04.FR.12 and
  errata 2026-09, item 2.30).
  ([#81](https://github.com/evcorehq/ocpp-conformance/pull/81))
- The server certificate of the rig also has the name `host.docker.internal`, so
  a station in a container can connect with security profiles 2 and 3.
- The strictness suite in `strict/` proves 117 rules of OCPP 1.6, 2.0.1 and 2.1
  against the real core and two gateways, one of them with TLS. The maintainer
  locks a file of rules with their GPG signature. The workflow `strict.yml` runs
  the suite for every repository of the engine. `docs/strict.md` and ADR 0001
  explain it.
- The lock of the suite also holds the files that build and start the engine, and
  refuses a `replace` in `go.mod`. The text of a rule must be in the requirement
  that its source names.
- `strict.sh sign` and `remove` refuse a lock that CI would refuse: one where a
  stable file uses a candidate, or a candidate uses a stable rule file.
- The workflow `Rig engine` runs all stories against `main` of the engine once a
  week, and by hand with `all`.
- The rig makes a certificate revocation list, which the gateway needs for
  security profile 3.
- The engine target of the rig runs ocpp v0.11.1 and ocppgateway v0.4.1, the
  tcsms with the shared API, and a Valkey server as the queue between them.

### Bug Fixes

- Three cases of OCPP 2.1 count for the certificate Bidirectional Power Transfer,
  not for Smart Charging (errata 2026-09, item 5.4).

### Documentation

- `discrepancies.md` has D-027 to D-029.
- The three draft PICS and the certification maps name the engine of 31 December
  2026 and its runs. It passes every case.
- `CONTRIBUTING.md` says when the module path needs the major version, such as
  `/v2`.

### Build System

- CI keeps the Go modules and the compiled code between runs, and skips its jobs
  on `main` when a pull request passed with the same files.
- `govulncheck` runs in the Test job of a pull request. The Security workflow
  runs every Sunday only.
- `scripts/release.sh` does not fuzz again: Full tests did it for the same files.
- `scripts/release.sh` stops when the Full tests workflow did not pass for the
  files that it releases.
- The workflow Weekly is now Full tests, and Weekly Security is now Security.
- `make test-fuzz` fails when a package does not compile. Before, it left out the
  fuzz targets of that package and passed.
- CI also shows the compile errors of `go vet` at their line in the pull request.
- `rig/octane.commit` and the results name the new commit ids of Octane, whose
  history was rewritten. The Octane code is the same.
- `scripts/release.sh` also stops for an untracked file, and removes the local
  tag when a hook or a rule declines it at every push address of origin, so the
  release can run again.
- `make api-diff`, the check for a breaking change in CI and the annotations of
  CI handle a base without a `go.mod`, a long list of commits and a file name
  with a comma.
- CI shows the last diagnostic of a tool also when its output has no line break
  at the end.
- The engine target of the rig runs on PostgreSQL 16, the oldest version that the
  engine supports, in place of 19.

## [v0.1.0] - 2026-12-28

The first release. The API can change in any version before v1.0.0.

### Documentation

- Each package has a README with its overview, its examples if it has any, and an
  index. `make readmes` writes them from the Go doc comments, and CI checks
  them.
- New examples for `engine` and `citrineosv1`. The module page lists the parts.

### BREAKING CHANGES

- The exported functions of `engine` and `citrineosv1` take the types of
  `github.com/evcorehq/octaneadapters`, the new name of
  `github.com/evcorehq/octane-adapters`. Change your imports too. The rig builds
  the gateway from `evcorehq/ocppgateway`, the new name of
  `evcorehq/ocpp-gateway`.
- The package `peers` and the program `cmd/peers` moved to
  [octane-adapters](https://github.com/evcorehq/octane-adapters) as `lab` and
  `cmd/lab`.

### Features

- ISO 15118 of OCPP 2.0.1: `certification-ocpp-2.0.1.md` has the 37 cases of the
  profile, of which 18 are new and 19 are Smart Charging cases too. The engine
  passes all of them, so it passes the 231 cases of the four profiles. The draft
  PICS claims ISO 15118 Support. The rig pins the programs and the Octane commit
  that have it.
- The section "ISO 15118 Support" of `certification-ocpp-2.1.md`, and so
  `certificates.json`, lists the Smart Charging cases that the profile needs too.
  It has 44 mandatory cases, not 25. `octane score` could call a CSMS ready for
  this profile without them.
- New results of 27 December 2026, three runs each. The engine passes every story.
  CitrineOS v2.1.0 passes 14 of the 18 new cases of OCPP 2.0.1.
- D-015, D-017, D-018 and D-022 name the cases of OCPP 2.0.1 too.
- The rig pins the CitrineOS adapter that adds the group of an idTag when it is
  missing. Octane counted the refusal as a failure of CitrineOS.
- Both CitrineOS targets of the rig have two more ports, 8445 and 8446, with an
  ECDSA certificate for security profiles 2 and 3. `rig/run.sh` gives them to
  Octane with `RIG_TLS_ECDSA_ENDPOINT` and
  `RIG_CLIENT_CERTIFICATE_ECDSA_ENDPOINT` (Octane ADR 0037). CitrineOS supports
  the four required cipher suites this way, so D-005 is closed.
- The rig runs the program `lab` of octane-adapters next to each target. It is a
  contract certificate provider too, and CitrineOS v2.1.0 uses it. The setting
  `RIG_PEERS` is now `RIG_LAB`.
- The rig makes an expired certificate of the station and one of another station,
  gives Octane a real VAT number (`RIG_VAT_NUMBER`), and connects the reference
  CSMS to the contract certificate provider. The stories that need them ask for
  more proof (Octane ADR 0040 and ADR 0041).
- New results of 26 December 2026, three runs each. The engine passes every story,
  also with the stricter checks. CitrineOS v2.1.0 now proves every mandatory case
  of OCPP 2.0.1 Core and Advanced Security, and 13 of 25 of ISO 15118 in OCPP 2.1.
- `certificates.json`: the test cases of each certificate and the stories that
  prove them, for `octane score --certificates`. `scripts/certificates.sh`
  makes it from the certification maps.
- TC_A_06 of OCPP 2.0.1 and 2.1 has a story of its own,
  `chargingstation_tls_version_refused`. It shared one with TC_A_04, so a CSMS
  without the four cipher suites failed both cases.
  CitrineOS v2.1.0 passes it.
- The rig pins the Octane commit with `octane score` and that story.
- The rig pins the Octane commit whose stations answer each command that no story
  waits for (Octane ADR 0036), and uses octane-adapters v0.1.0.
- The rig pins the reference CSMS that sends only the transaction limits that a
  station reported (E16.FR.12), and the Octane commit whose stories report them
  (D-024).
- The rig pins the engine that refuses a scheduled `EnterService` or `Gradients`
  control (R04.FR.14), and the Octane commit whose story sends `EnterService` as
  a default control. Step 9 of TC_R_107 asks for the opposite, which is an error
  in the test case (D-023), reported to the Open Charge Alliance on 2026-12-26.
- The rig pins the core and the gateway that serve several operators. The rig
  uses the default operator, so no setting changes. The test of a core restart
  looks for the held message under the new queue key, `default/cp01`.
- [results/README.md](results/README.md) has the Octane scores of the engine and
  of CitrineOS v2.1.0, from three runs each. The certification maps use these
  runs. CitrineOS passes 13 cases of OCPP 2.0.1 and 2.1 that it did not pass
  before: the rig gives it a certificate authority, and the stations answer the
  requests that it sends by itself. Three cases moved to "discrepancy" (D-012 and
  D-015). D-009, D-010 and D-018 are closed, and D-022 is new.
- **Breaking:** the packages `control` and `citrineos` and the program
  `cmd/citrineos-adapter` are in
  [octane-adapters](https://github.com/evcorehq/octane-adapters) now. Change the
  import path to `github.com/evcorehq/octane-adapters`. The rig builds the
  CitrineOS adapter from there, at the version in `go.mod`.
- **Breaking:** the build argument of the `Dockerfile` is `PROGRAM`, with the
  package of the program, in place of `ADAPTER`.
- `rig/citrineos-v1.5.1`: a rig target for the CitrineOS that has an official
  OCPP 2.0.1 certificate, to check what `octane score` says about certificates.
  The package `citrineosv1` and `cmd/citrineos-v1-adapter` are its control
  adapter. The workflow of the rig has the input `target`.
- `cmd/latency` gives the stations of that target the latency of a mobile
  network.
- `rig/run.sh` prints the progress of the stories, and takes `RIG_OCPP_VERSION`.
- Smart Charging of OCPP 2.0.1: `certification-ocpp-2.0.1.md` has its 22 cases
  now, 213 in all, and four cases of external charging limits that do not count
  for the certificate. The engine passes all of them. All 593 stories of the
  three versions pass (runs 18f4a9b64bfea4a1, 18f4a9a846d0ebb2,
  18f4ab58fdddde72 and 18f4ab4c2d6df062). CitrineOS passes 183 of the 213 cases
  and 209 of the 314 of OCPP 2.1. In 18 of the 22 cases of Smart Charging,
  D-015 stops it, which holds for OCPP 2.0.1 too.
- `pics-ocpp-2.0.1.md` claims Smart Charging.
- The rig pins the current gateway, core and reference CSMS, and the Octane
  commit that refuses two stories with the same id.
- A run by hand of the rig workflows takes a list of story paths of any length:
  the name of its concurrency group does not hold the list.
- OCPP 2.1 stations. The control contract takes `ocppVersion` "2.1"
  (`control.Version21`) and the actions that a CSMS sends in that version. Both
  adapters register such a station, with its password as text. The rig runs the
  stories of all three versions.
- `certification-ocpp-2.1.md`: the certification map of OCPP 2.1, with the 314
  cases of all six profiles. The engine passes all of them (runs
  18f4a372a8af121c and 18f4a564505939b5): 568 of 568 stories, with the ones of
  OCPP 1.6 and 2.0.1. CitrineOS passes 206 of the 314 cases (runs
  18f4a34fb60a7383 and 18f4a5525977fe29).
- `pics-ocpp-2.1.md`: the draft PICS of OCPP 2.1. It claims all six profiles.
- `discrepancies.md`: D-013 to D-021, where CitrineOS v2.1.0 does not follow
  OCPP 2.1. All but D-017 are simple. For D-017, the engine keeps Rejected, as
  K15.FR.12 and TC_K_55 say.
- **Breaking:** the operator steps of OCPP 2.1 (Octane ADR 0031). The contract
  limits a transaction, provides charging profiles, pays at a terminal, scans a
  QR code, and provisions the account of a driver. `control.Target` has the new
  methods `LimitTransaction`, `ProvideChargingProfiles`, `Pay` and `ScanQRCode`,
  `control.IDToken` the field `Account`, and `engine.Config` the field
  `WebPaymentSecret`. The CitrineOS target answers them with
  `control.ErrNotSupported`.
- An id token with a type follows the rules of OCPP 2.1, which are wider than
  the ones of OCPP 2.0.1: an identifier has up to 255 characters, and a type is
  any text of up to 20. `github.com/evcorehq/ocpp21types` replaces
  `github.com/evcorehq/ocpp201types`.
- The engine passes all 191 cases of `certification-ocpp-2.0.1.md`: 264 of
  264 stories of both versions (run 18f499ba59eb966b). CitrineOS passes 230
  stories (run 18f49295510c2500), and 180 of the 191 cases.
- `pics-ocpp-2.0.1.md`: the draft PICS of OCPP 2.0.1. It claims Core and
  Advanced Security.
- `discrepancies.md`: D-010 to D-012, where CitrineOS v2.1.0 does not follow
  OCPP 2.0.1. All are simple.
- The rig sets a price per kWh in the reference CSMS, and a run of all
  stories may take 60 minutes.
- The control contract provisions an OCPP 2.0.1 id token: `type` and `groupId`
  in the body, checked against the rules of that version with
  `github.com/evcorehq/ocpp201types`. `control.IDToken` has the fields `Type`
  and `GroupID`, and its status is text, because the versions have different
  statuses.
- OCPP 2.0.1 stations. The control contract takes `ocppVersion` "2.0.1" and
  the actions that a CSMS sends in that version, `control.Station` has the new
  field `OCPPVersion`, and both adapters register such a station, with its
  password as text. The rig runs the stories of both versions.
- `certification-ocpp-2.0.1.md`: the certification map of OCPP 2.0.1, with the
  191 cases of Core and Advanced Security for a CSMS.
- The engine adapter sets the BootNotification answer of a station, and stores
  the `parentIdTag` of an id token.
- The engine passes all 72 cases of `certification.md`: 82 of 82 stories (run
  18f4795d636bb9d2), TC_074 and TC_077 included. CitrineOS passes 58 (run
  18f4793b537596dd).
- `pics-ocpp-1.6.md` claims Core, Smart Charging and Advanced Security.
- The rig renews the certificate of a station: the reference CSMS signs it
  with the root certificate of the rig.
- The five Smart Charging cases (TC_056, TC_057, TC_059, TC_066 and TC_067)
  pass on both targets. The engine passes 79 of 79 stories (run
  18f477816bcf2617), CitrineOS 58 of 79 (run 18f4776554cd8280).
- The rig runs security profile 3: `rig/make-certificates.sh` makes the client
  certificate of the station, and both targets have a port that asks for it.
  The control contract has the fields `serialNumber` and `organizationName`,
  and the engine adapter registers them with `SetCertificateSubject`. The
  CitrineOS adapter stores the serial number of the station.
- TC_087 passes on the engine: 80 of 80 stories (run 18f478b684333c9c).
  CitrineOS passes 58 (run 18f4789e9f95be02): it accepts the station, but
  fails TC_087 on two cipher suites (D-005).
- `discrepancies.md`: D-008, CitrineOS v2.1.0 does not check the
  organizationName of a client certificate.
- `results/engine`: run 18f46b007f8bab69, 74 of 74 stories pass on the core
  that the draft PICS names (0ae4f14).
- The rig sends the API token that the core asks for (engine ADR 0034): the
  core, the reference CSMS and the control adapter share a test token.
- `pics-ocpp-1.6.md`: the draft PICS for the OCPP 1.6 Core certificate. It
  claims all 13 optional and conditional cases.
- `results/engine`: run 18f45b6178235d7d, 74 of 74 stories pass on the core
  17326be.
- `TestEngineKeepsSessionState`: a core that starts anew reads the session
  of a station from PostgreSQL, through the Data API.
- `rig-engine.yml` runs once a week and on pull requests that change the
  rig, as `rig-citrineos.yml` does.
- The engine passes all 74 stories (run 18f45a78d54cb295), and with them every
  Core case of `certification.md`, the 51 mandatory ones and the 13 others.
  CitrineOS run 18f45a6f991901e6 of the same stories: 53 pass.
- `discrepancies.md`: D-004 to D-007, where CitrineOS v2.1.0 breaks a
  requirement of the Security Whitepaper. All are simple.
- The rig runs security profiles 1 and 2: `rig/make-certificates.sh` makes
  the test certificates, and each target has a port with TLS. The control
  contract has the field `securityProfile`, and the engine adapter registers
  the stations through the Administration API.
- The engine passes 62 of 62 stories (run 18f455dd03461d84), now with its
  state in PostgreSQL. CitrineOS run 18f4564aa0d18996 of the same stories:
  47 pass. `certification.md` maps 23 more Core cases (local list,
  reservations, diagnostics, trigger and refused commands), and TC_051 is
  no longer partial. The new status "no endpoint" marks a case that
  CitrineOS v2.1.0 cannot run.
- The engine target pins the gateway at 679b125, the core at 160f377, the
  reference CSMS at 1697d94 and Octane at da0e07c. `rig-citrineos.yml`
  takes the input `stories`.
- `results/citrineos-v2.1.0`: run 18f35d6e808fbf66 (local, with wire
  traces) of the engine run's 36 stories at the pinned Octane commit. 33
  pass; the rest are D-001 and the reservation stories. The CitrineOS
  column of `certification.md` says "passes" for the 28 cases whose story
  passed.
- `certification.md`: TC_010, TC_011_1, TC_011_2, TC_012, TC_013, TC_014,
  TC_019_1 and TC_019_2 name full stories, which pass on both targets;
  their partial-coverage rows are gone.
- `results/engine`: the first recorded engine run (18f35d75fc4cf83f, from
  the `Rig engine` workflow). 34 of 36 stories pass; TC_051 fails in its
  prerequisite story. `octane compare` against CitrineOS finds only D-001
  and an empty GetConfiguration `key` list. The Engine column of
  `certification.md` is set.
- `rig-engine.yml` takes the inputs `stories` and `tests`. `rig/octane.commit`
  moves to 60c7625, where each story result carries its wire trace.
- `discrepancies.md`: D-002 (CitrineOS v2.1.0 answers every 1.6 schema
  fault with FormationViolation) and D-003 (it answers HTTP 401 to a
  station that reconnects at once), both simple.
- `TestEngineKeepsSocketWhileCoreRestarts`: the end-to-end test of the
  gateway's recovery rule. Octane holds a station on the gateway while the
  test stops the engine's core, and starts it again only once a frame of
  the station waits in the queue (it fails when none came within 27
  seconds); the Heartbeat the station sent meanwhile must be answered on
  the same socket once the core is back. `rig-engine.yml` runs it too.
- The engine target pins the gateway at e00d8f7 and the core at 42ac81f,
  their first merged programs, and the gateway waits until the core is
  healthy.

- The engine target of the rig: `rig/engine/compose.yaml` starts
  PostgreSQL 19, `ocpp-gateway`, the core (`ocpp`) and `reference-csms`,
  each built from its repository at a pinned commit, or at the ref in
  `RIG_OCPP_REF`, `RIG_OCPP_GATEWAY_REF` and `RIG_REFERENCE_CSMS_REF`.
  `make rig-engine` runs the stories against it through the gateway on
  port 9000. The engine does not pass them yet.
- `engine` and `cmd/engine-adapter`: the control adapter for the engine.
  It provisions an id token with its status through the token API of the
  reference CSMS. Registering a station, the BootNotification answer and
  commands answer `501 not_supported` until the engine's 1.6 Command API
  exists. The engine target runs it on port 8100, and points the core's
  `OCPP_DECIDER_ADDRESS` at the reference CSMS Decider (port 8082).
- The engine adapter sends commands through the operator commands of the
  reference CSMS. It answers once no early refusal came within 2 seconds
  and lets the request finish in the background, since the station
  answers the CALL only after the control call returns. An unknown action
  answers `501 not_supported`; an unknown route (a wrong URL or an older
  reference CSMS) answers `503 csms_unavailable`, so it never passes for a
  skipped story; "engine failed" answers `502 csms_refused`. Its setting
  `REFERENCE_CSMS_TOKEN_API_URL` is now `REFERENCE_CSMS_URL`. The engine
  target pins the reference CSMS at a21519a and sets
  `OCPP_OPERATOR_API_LISTEN_ADDRESS`.
- The `Dockerfile` builds either adapter, chosen with the build argument
  `ADAPTER` (default `citrineos-adapter`).
- `rig/smoke-control.sh` accepts `501 not_supported` as well as 204 when
  the target sets `RIG_CONTROL_ALLOW_NOT_SUPPORTED=1`; the engine target
  does, until its adapter supports every operation.
- `rig/run.sh` reads the defaults of a target from
  `rig/<target>/target.env`, and waits until the target's OCPP-J endpoint
  accepts connections before it runs the stories.
- `make rig-up` and `make rig-down` take `RIG_TARGET`; `make test-e2e`
  takes `E2E_RUN`. The end-to-end test `TestEngineStoriesPass` and the
  workflow `rig-engine.yml` (by hand only, for now) run the engine target.

- `certification.md`: the 72 OCPP 1.6 certification test case ids for a
  Central System, by profile, all "not started".
- `discrepancies.md`: the empty discrepancy log, its columns and the rule
  that tells a simple discrepancy from a complex one.
- `certification.md` maps the 23 Octane 1.6 stories to the test cases they
  cover: 9 cases in full, 9 in part, and lists the 8 stories that cover no
  case.
- The rig: a compose file for the CitrineOS v2.1.0 target, `rig/run.sh`
  and `make rig-citrineos`. They run Octane stories against the target
  and store the report in `results/citrineos-v2.1.0/`.
- CI workflow `rig-citrineos.yml`: runs the rig by hand, every week, and
  on pull requests that change the rig.
- `control`: serves Octane's control contract, version 1 (Octane ADR 0021),
  for any CSMS. It checks every request against OCPP 1.6 with
  `ocpp16types` before it calls the CSMS-specific `Target`. It answers
  503 `csms_unavailable` when the CSMS cannot be reached, and 400 for an
  unknown field, trailing data or the `ConcurrentTx` token status.
- `citrineos`: the `Target` for CitrineOS v2.1.0, through its REST API and
  its GraphQL API only. It stores a station's `basicAuthPassword` through
  `setStationPassword`.
- `cmd/citrineos-adapter` and its `Dockerfile`: the control adapter
  program. The CitrineOS v2.1.0 rig target now runs it with the GraphQL
  engine, and `rig/smoke-control.sh` checks it on every rig run.

### Bug Fixes

- `rig/run.sh` finds the control adapter and the lab in every run. Before, it
  now and then ran the stories without them, and most stories were skipped.
- The rig gives CitrineOS a certificate authority, so it can sign the
  certificate that a station asks for. `rig/make-certificates.sh` makes an
  intermediate CA (`chain.pem`, `chain.key` and `subca.key` replace `rsa.pem`
  and `rsa.key`), and the CitrineOS adapter stores the `organizationName` of an
  OCPP 2.x station, which CitrineOS compares with the certificate request.
- `rig/run.sh` passes the control adapter to Octane with
  `--control-endpoint`. Before, the stories' operator steps were only
  logged, so no CSMS-initiated story could pass against CitrineOS.
- `rig/octane.yml` sets every parameter of Octane's OCPP 1.6 stories:
  `idTag`, `unknown_idTag`, `expired_idTag`, `blocked_idTag`,
  `transactionId`, `meterValue`, `key` and `value` are new.

### Build System

- CI and the Weekly workflow run the tests on the latest stable Go only. The
  other CI jobs still compile the module with the minimum version in `go.mod`.
- CI runs the short checks in one job. The Weekly workflow runs on Sundays and on
  `release/` branches, not on each merge to `main`. The Dependency Review
  workflow is removed; `govulncheck` still checks each pull request.
- `rig/octane.yml` drops `transactionId`: no story at the pinned Octane
  commit declares it.
- Add bats tests of the release scripts (`scripts/*.bats`, from the shared
  template), the `make test-scripts` target and the CI job "Script tests",
  which the required checks now include.
- Adopt the testing policy in [docs/testing.md](docs/testing.md): each test
  file has one level (unit, functional, integration or end-to-end) set by its
  name and build constraint. CI runs every level once under `-race`, holds
  each package to 70% coverage (`cmd/*` to 50%) and checks the level of each
  test file. New `make` targets: `check`, `test-unit`, `test-functional`,
  `test-integration`, `test-coverage-html`, `lint-levels`. `make test-all`,
  `make test-postgres`, the `postgres` CI job and the `race`, `fuzz`, `bench`
  and `postgres` build tags are gone. The rig runs are the end-to-end level:
  `rig/rig_e2e_test.go` (`//go:build e2e`) and `make test-e2e`, which the
  `rig-citrineos.yml` workflow now runs.
  ([#8](https://github.com/evcorehq/ocpp-conformance/pull/8))
- Add the shared tooling of the evcore Go repositories: CI (lint, tests with
  the race detector, API diff), Makefile, release script, docs layout,
  AGENTS.md and the license files.
- Restore the Dependency Review workflow: it checks the dependencies a pull
  request adds or changes, now that the dependency graph is on.
- `scripts/annotate-go-diagnostics.sh` also works with bash 3.2, the version of
  macOS. Its tests failed there, so `scripts/release.sh` stopped before the tag.
  ([#44](https://github.com/evcorehq/ocpp-conformance/pull/44))
- Dependabot looks for new versions on the first day of every other month, at
  00:00 UTC, and no longer every Monday.
  ([#49](https://github.com/evcorehq/ocpp-conformance/pull/49))

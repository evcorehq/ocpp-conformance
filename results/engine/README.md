# Engine results

Recorded Octane run reports against the engine target
([rig/engine](../../rig/engine/README.md)). Each run is one folder, named
by its Octane run id, with `octane.json` and `output.xml`.

`make rig-engine` writes a new folder here. Git ignores these folders, so
a local run is never committed by accident. A recorded run is added by
pull request with `git add -f`.

## Recorded runs

| Run id | Engine | Octane | Stories | Result | Source |
| --- | --- | --- | --- | --- | --- |
| [18f35d75fc4cf83f](18f35d75fc4cf83f/) | gateway e00d8f7, core 42ac81f, reference CSMS a21519a | 60c7625 (`rig/octane.commit`) | the stories of [certification.md](../../certification.md), the four full stories of octane#31, `transaction_remotestart_accepted` and the prerequisites: 36 in all | 34 passed, 1 failed (`connector_reservation_faulted`), 1 skipped (`connector_cancelreservation_accepted`) | [CI run 50886872349](https://github.com/evcorehq/ocpp-conformance/actions/runs/50886872349) |
| [18f455dd03461d84](18f455dd03461d84/) | gateway 679b125, core 160f377, reference CSMS 1697d94 | da0e07c (`rig/octane.commit`) | the 36 stories of the first run and the 26 new stories for local list, reservations, diagnostics, trigger and refused commands: 62 in all | 62 passed | [CI run 51689522384](https://github.com/evcorehq/ocpp-conformance/actions/runs/51689522384) |
| [18f45a78d54cb295](18f45a78d54cb295/) | gateway af472ad (two nodes, one with TLS), core a4316ee, reference CSMS d62e1af | edcab15 (`rig/octane.commit`) | all 74 stories: the 62 of the run before, the 11 security stories and `station_heartbeat_after_idle` | 74 passed | [CI run 51700532883](https://github.com/evcorehq/ocpp-conformance/actions/runs/51700532883) |
| [18f45b6178235d7d](18f45b6178235d7d/) | gateway af472ad (two nodes, one with TLS), core 17326be, reference CSMS d62e1af | edcab15 (`rig/octane.commit`) | the same 74 stories | 74 passed | [CI run 51702419426](https://github.com/evcorehq/ocpp-conformance/actions/runs/51702419426) |
| [18f46b007f8bab69](18f46b007f8bab69/) | gateway bf2897c (two nodes, one with TLS), core 0ae4f14, reference CSMS d71f844 | edcab15 (`rig/octane.commit`) | the same 74 stories | 74 passed | [CI run 51738505239](https://github.com/evcorehq/ocpp-conformance/actions/runs/51738505239) |
| [18f477816bcf2617](18f477816bcf2617/) | gateway bf2897c (two nodes, one with TLS), core 0cc7b98, reference CSMS a0e3bd0 | ecd3371 (`rig/octane.commit`) | the same 74 stories and the 5 of Smart Charging | 79 passed | [CI run 51768063364](https://github.com/evcorehq/ocpp-conformance/actions/runs/51768063364) |
| [18f478b684333c9c](18f478b684333c9c/) | gateway b20f22d (two nodes, one with TLS), core a4ca6e1, reference CSMS a0e3bd0 | 17af668 (`rig/octane.commit`) | the same 79 stories and `station_clientcertificate_accepted` | 80 passed | [CI run 51770827070](https://github.com/evcorehq/ocpp-conformance/actions/runs/51770827070) |
| [18f4795d636bb9d2](18f4795d636bb9d2/) | gateway b20f22d (two nodes, one with TLS), core 97603cc, reference CSMS fa9c484 | 9cd1dae (`rig/octane.commit`) | the same 80 stories, `certificate_renew_accepted` and `certificate_renew_rejected` | 82 passed | [CI run 51772292874](https://github.com/evcorehq/ocpp-conformance/actions/runs/51772292874) |
| [18f492b7a91418be](18f492b7a91418be/) | gateway b20f22d (two nodes, one with TLS), core 0a43e9b, reference CSMS a669f2e | 52d85e6 (`rig/octane.commit`) | the same 82 stories and the 182 of OCPP 2.0.1: 264 in all | 264 passed | [CI run 51829095495](https://github.com/evcorehq/ocpp-conformance/actions/runs/51829095495) |
| [18f499ba59eb966b](18f499ba59eb966b/) | gateway b20f22d (two nodes, one with TLS), core 9272343, reference CSMS f8f1ba6 | 52d85e6 (`rig/octane.commit`) | the same 264 stories | 264 passed | [CI run 51844380766](https://github.com/evcorehq/ocpp-conformance/actions/runs/51844380766) |
| [18f4a0fc618b9c3b](18f4a0fc618b9c3b/) | gateway b20f22d (two nodes, one with TLS), core 3701557, reference CSMS 5df1e39 | dbb17e1 (`rig/octane.commit`) | the stories of OCPP 2.0.1 and OCPP 2.1: 367 in all | 367 passed | [CI run 51859695520](https://github.com/evcorehq/ocpp-conformance/actions/runs/51859695520) |
| [18f4a372a8af121c](18f4a372a8af121c/) | gateway b20f22d (two nodes, one with TLS), core d6d995b, reference CSMS 7ce492f | cb1ee89 (`rig/octane.commit`) | the stories of OCPP 1.6 and OCPP 2.0.1, and the runs of the latter in OCPP 2.1: 435 in all | 435 passed | [CI run 51864756901](https://github.com/evcorehq/ocpp-conformance/actions/runs/51864756901) |
| [18f4a564505939b5](18f4a564505939b5/) | the same | 5634497 (`rig/octane.commit`) | the stories that only OCPP 2.1 has, and the prerequisites: 137 in all | 137 passed | [CI run 51868630827](https://github.com/evcorehq/ocpp-conformance/actions/runs/51868630827) |
| [18f4a9b64bfea4a1](18f4a9b64bfea4a1/) | gateway 70a5f7d (two nodes, one with TLS), core 17a4194, reference CSMS 60ff3b3 | cf3dd30 (`rig/octane.commit`) | the stories that only OCPP 2.1 has, and the prerequisites: 112 in all | 112 passed | [CI run 51877514151](https://github.com/evcorehq/ocpp-conformance/actions/runs/51877514151) |
| [18f4a9a846d0ebb2](18f4a9a846d0ebb2/) | gateway 70a5f7d (two nodes, one with TLS), core 17a4194, reference CSMS 60ff3b3 | cf3dd30 (`rig/octane.commit`) | the stories of OCPP 2.0.1 from `evse_*` to the end of the alphabet, and their runs in OCPP 2.1: 235 in all | 235 passed | [CI run 51877506843](https://github.com/evcorehq/ocpp-conformance/actions/runs/51877506843) |
| [18f4ab58fdddde72](18f4ab58fdddde72/) | gateway 70a5f7d (two nodes, one with TLS), core 17a4194, reference CSMS 60ff3b3 | c037236 (`rig/octane.commit`) | the stories of OCPP 1.6, and the ones of OCPP 2.0.1 up to `displaymessage_*` with their runs in OCPP 2.1, without the charging profiles: 214 in all | 214 passed | [CI run 51880756066](https://github.com/evcorehq/ocpp-conformance/actions/runs/51880756066) |
| [18f4ab4c2d6df062](18f4ab4c2d6df062/) | gateway 70a5f7d (two nodes, one with TLS), core 17a4194, reference CSMS 60ff3b3 | c037236 (`rig/octane.commit`) | the stories of charging profiles and composite schedules, in OCPP 2.0.1 and OCPP 2.1: 44 in all | 44 passed | [CI run 51880759747](https://github.com/evcorehq/ocpp-conformance/actions/runs/51880759747) |
| [18f4b5d87f189bfc](18f4b5d87f189bfc/) | gateway 70a5f7d (two nodes, one with TLS), core 17a4194, reference CSMS 60ff3b3 | c2c90b0 (`rig/octane.commit`) | all 487 stories of OCPP 1.6 and OCPP 2.0.1, and the runs of the latter in OCPP 2.1. Run 1 of 3 for the [score](../README.md) | 487 passed | [CI run 51901113869](https://github.com/evcorehq/ocpp-conformance/actions/runs/51901113869) |
| [18f4b5e19472a7f8](18f4b5e19472a7f8/) | gateway 70a5f7d (two nodes, one with TLS), core 17a4194, reference CSMS 60ff3b3 | c2c90b0 (`rig/octane.commit`) | all 487 stories of OCPP 1.6 and OCPP 2.0.1, and the runs of the latter in OCPP 2.1. Run 2 of 3 for the [score](../README.md); `octane.json` only | 487 passed | [CI run 51901146421](https://github.com/evcorehq/ocpp-conformance/actions/runs/51901146421) |
| [18f4b5e107bf429a](18f4b5e107bf429a/) | gateway 70a5f7d (two nodes, one with TLS), core 17a4194, reference CSMS 60ff3b3 | c2c90b0 (`rig/octane.commit`) | all 487 stories of OCPP 1.6 and OCPP 2.0.1, and the runs of the latter in OCPP 2.1. Run 3 of 3 for the [score](../README.md); `octane.json` only | 487 passed | [CI run 51901176495](https://github.com/evcorehq/ocpp-conformance/actions/runs/51901176495) |
| [18f4b5dc4b9e7435](18f4b5dc4b9e7435/) | gateway 70a5f7d (two nodes, one with TLS), core 17a4194, reference CSMS 60ff3b3 | c2c90b0 (`rig/octane.commit`) | the stories that only OCPP 2.1 has, and the prerequisites. Run 1 of 3 for the [score](../README.md) | 112 passed | [CI run 51901122138](https://github.com/evcorehq/ocpp-conformance/actions/runs/51901122138) |
| [18f4b5e1d724e7bf](18f4b5e1d724e7bf/) | gateway 70a5f7d (two nodes, one with TLS), core 17a4194, reference CSMS 60ff3b3 | c2c90b0 (`rig/octane.commit`) | the stories that only OCPP 2.1 has, and the prerequisites. Run 2 of 3 for the [score](../README.md); `octane.json` only | 112 passed | [CI run 51901153981](https://github.com/evcorehq/ocpp-conformance/actions/runs/51901153981) |
| [18f4b5e72a48f21e](18f4b5e72a48f21e/) | gateway 70a5f7d (two nodes, one with TLS), core 17a4194, reference CSMS 60ff3b3 | c2c90b0 (`rig/octane.commit`) | the stories that only OCPP 2.1 has, and the prerequisites. Run 3 of 3 for the [score](../README.md); `octane.json` only | 112 passed | [CI run 51901184044](https://github.com/evcorehq/ocpp-conformance/actions/runs/51901184044) |
| [18f4df955892acdf](18f4df955892acdf/) | gateway 3096965 (two nodes, one with TLS), core 6602f3e, reference CSMS 03f3780 | 6307b0e (`rig/octane.commit`) | all 489 stories of OCPP 1.6 and OCPP 2.0.1, and the runs of the latter in OCPP 2.1. Run 1 of 3 for the [score](../README.md) | 489 passed | [CI run 51985823855](https://github.com/evcorehq/ocpp-conformance/actions/runs/51985823855) |
| [18f4df9d2b43d489](18f4df9d2b43d489/) | gateway 3096965 (two nodes, one with TLS), core 6602f3e, reference CSMS 03f3780 | 6307b0e (`rig/octane.commit`) | all 489 stories of OCPP 1.6 and OCPP 2.0.1, and the runs of the latter in OCPP 2.1. Run 2 of 3 for the [score](../README.md); `octane.json` only | 489 passed | [CI run 51985833906](https://github.com/evcorehq/ocpp-conformance/actions/runs/51985833906) |
| [18f4df96d3abfade](18f4df96d3abfade/) | gateway 3096965 (two nodes, one with TLS), core 6602f3e, reference CSMS 03f3780 | 6307b0e (`rig/octane.commit`) | all 489 stories of OCPP 1.6 and OCPP 2.0.1, and the runs of the latter in OCPP 2.1. Run 3 of 3 for the [score](../README.md); `octane.json` only | 489 passed | [CI run 51985843686](https://github.com/evcorehq/ocpp-conformance/actions/runs/51985843686) |
| [18f4df9538f766d0](18f4df9538f766d0/) | gateway 3096965 (two nodes, one with TLS), core 6602f3e, reference CSMS 03f3780 | 6307b0e (`rig/octane.commit`) | the stories that only OCPP 2.1 has, and the prerequisites. Run 1 of 3 for the [score](../README.md) | 112 passed | [CI run 51985826539](https://github.com/evcorehq/ocpp-conformance/actions/runs/51985826539) |
| [18f4e0364128ebd0](18f4e0364128ebd0/) | gateway 3096965 (two nodes, one with TLS), core 6602f3e, reference CSMS 03f3780 | 6307b0e (`rig/octane.commit`) | the stories that only OCPP 2.1 has, and the prerequisites. Run 2 of 3 for the [score](../README.md); `octane.json` only | 112 passed | [CI run 51987111043](https://github.com/evcorehq/ocpp-conformance/actions/runs/51987111043) |
| [18f4df9706e5c1af](18f4df9706e5c1af/) | gateway 3096965 (two nodes, one with TLS), core 6602f3e, reference CSMS 03f3780 | 6307b0e (`rig/octane.commit`) | the stories that only OCPP 2.1 has, and the prerequisites. Run 3 of 3 for the [score](../README.md); `octane.json` only | 112 passed | [CI run 51985846375](https://github.com/evcorehq/ocpp-conformance/actions/runs/51985846375) |
| [18f5346c02ac934a](18f5346c02ac934a/) | gateway 618405b (two nodes, one with TLS), core 8fd325b, reference CSMS 03b28bb | fd4c489 (`rig/octane.commit`) | all 524 stories of OCPP 1.6 and OCPP 2.0.1, and the runs of the latter in OCPP 2.1. Run 1 of 3 for the [score](../README.md) | 524 passed | [CI run 52162193944](https://github.com/evcorehq/ocpp-conformance/actions/runs/52162193944) |
| [18f536f4a51f2a82](18f536f4a51f2a82/) | gateway 618405b (two nodes, one with TLS), core 8fd325b, reference CSMS 03b28bb | fd4c489 (`rig/octane.commit`) | all 524 stories of OCPP 1.6 and OCPP 2.0.1, and the runs of the latter in OCPP 2.1. Run 2 of 3 for the [score](../README.md); `octane.json` only | 524 passed | [CI run 52167909283](https://github.com/evcorehq/ocpp-conformance/actions/runs/52167909283) |
| [18f536fbf34a654d](18f536fbf34a654d/) | gateway 618405b (two nodes, one with TLS), core 8fd325b, reference CSMS 03b28bb | fd4c489 (`rig/octane.commit`) | all 524 stories of OCPP 1.6 and OCPP 2.0.1, and the runs of the latter in OCPP 2.1. Run 3 of 3 for the [score](../README.md); `octane.json` only | 524 passed | [CI run 52167913484](https://github.com/evcorehq/ocpp-conformance/actions/runs/52167913484) |
| [18f5346e929cba10](18f5346e929cba10/) | gateway 618405b (two nodes, one with TLS), core 8fd325b, reference CSMS 03b28bb | fd4c489 (`rig/octane.commit`) | the stories that only OCPP 2.1 has, and the prerequisites. Run 1 of 3 for the [score](../README.md) | 92 passed | [CI run 52162196235](https://github.com/evcorehq/ocpp-conformance/actions/runs/52162196235) |
| [18f536fa70ef7729](18f536fa70ef7729/) | gateway 618405b (two nodes, one with TLS), core 8fd325b, reference CSMS 03b28bb | fd4c489 (`rig/octane.commit`) | the stories that only OCPP 2.1 has, and the prerequisites. Run 2 of 3 for the [score](../README.md); `octane.json` only | 92 passed | [CI run 52167911342](https://github.com/evcorehq/ocpp-conformance/actions/runs/52167911342) |
| [18f536fd002c1a7d](18f536fd002c1a7d/) | gateway 618405b (two nodes, one with TLS), core 8fd325b, reference CSMS 03b28bb | fd4c489 (`rig/octane.commit`) | the stories that only OCPP 2.1 has, and the prerequisites. Run 3 of 3 for the [score](../README.md); `octane.json` only | 92 passed | [CI run 52167915538](https://github.com/evcorehq/ocpp-conformance/actions/runs/52167915538) |
| [18f65f383dc545e5](18f65f383dc545e5/) | gateway 7baf177 (two nodes, one with TLS), core 9176e6b, tcsms 73c45bc | fd4c489 (`rig/octane.commit`) | all stories of OCPP 1.6: 82 | 82 passed | [CI run 52987316007](https://github.com/evcorehq/ocpp-conformance/actions/runs/52987316007) |
| [18f65f3174740155](18f65f3174740155/) | gateway 7baf177 (two nodes, one with TLS), core 9176e6b, tcsms 73c45bc | fd4c489 (`rig/octane.commit`) | all stories of OCPP 2.0.1: 227 | 227 passed | [CI run 52987316007](https://github.com/evcorehq/ocpp-conformance/actions/runs/52987316007) |
| [18f65f28efed531d](18f65f28efed531d/) | gateway 7baf177 (two nodes, one with TLS), core 9176e6b, tcsms 73c45bc | fd4c489 (`rig/octane.commit`) | all stories of OCPP 2.1, with the runs of the ones of OCPP 2.0.1 in OCPP 2.1: 307 | 307 passed | [CI run 52987316007](https://github.com/evcorehq/ocpp-conformance/actions/runs/52987316007) |

## Runs 18f65f383dc545e5, 18f65f3174740155 and 18f65f28efed531d

The `Rig engine` workflow ran them by hand with the input `all`: one job for
each OCPP version. They are the first runs after the fixes of 31 December 2026:
the core takes a boot without the optional serialNumber (D-028), the gateway
checks a certificate revocation list, and the setpoint of the operation mode
ExternalSetpoint is allowed (D-027). The three draft PICS name these programs.

`octane compare` of 18f65f383dc545e5 against the CitrineOS run
18f4793b537596dd reports the same stories as run 18f4795d636bb9d2 below. Against
that run, one answer is different: in `transaction_reservation_parentidtag_accepted`
the engine now sends the parentIdTag of the idTag, in the answers to Authorize and
StartTransaction. The station also sends more: MeterValues with a transactionId.

## Runs 18f4a9b64bfea4a1, 18f4a9a846d0ebb2, 18f4ab58fdddde72 and 18f4ab4c2d6df062

The `Rig engine` workflow ran them by hand, each with a part of the stories in
the `stories` input. Four runs, because one takes longer than the limit of a
job. Together they have 593 stories, and cover the 72 cases of
[certification.md](../../certification.md), the 213 of
[certification-ocpp-2.0.1.md](../../certification-ocpp-2.0.1.md) and the 314 of
[certification-ocpp-2.1.md](../../certification-ocpp-2.1.md). Octane c037236
differs from cf3dd30 in no story but the id of
`chargingprofile_transaction_accepted`. An earlier draft PICS of
[OCPP 2.0.1](../../pics-ocpp-2.0.1.md) and [OCPP 2.1](../../pics-ocpp-2.1.md)
named these programs.

## Runs 18f4a372a8af121c and 18f4a564505939b5

The `Rig engine` workflow ran them by hand, with the `stories` input set to
`scenarios/v16 scenarios/v201` and to `scenarios/v21` with its prerequisites.
Two runs, because one takes longer than the limit of a job. Together they cover
the 72 cases of [certification.md](../../certification.md), the 191 of
[certification-ocpp-2.0.1.md](../../certification-ocpp-2.0.1.md) and the 314 of
[certification-ocpp-2.1.md](../../certification-ocpp-2.1.md). In the first run,
one engine serves OCPP 1.6, 2.0.1 and 2.1. Octane 5634497 differs from cb1ee89
only in contract ids of stories of the second run.

## Run 18f4a0fc618b9c3b

The `Rig engine` workflow ran it by hand, with the `stories` input set to
`scenarios/v201 scenarios/v21`. It is the first run with OCPP 2.1, and covers
the 194 cases of Core and Advanced Security in
[certification-ocpp-2.1.md](../../certification-ocpp-2.1.md) that have a story.

## Run 18f499ba59eb966b

The `Rig engine` workflow ran it by hand, with the `stories` input set to
`scenarios`. The core now sends no command to a station that it answered
Rejected (OCPP 2.0.1, B03.FR.03) and refuses an identity that the version does
not allow with HTTP 404. The reference CSMS sends the running cost of a
transaction (I02.FR.01), which the trace of `cost_running_updated` shows.

## Run 18f492b7a91418be

The `Rig engine` workflow ran it by hand, with the `stories` input set to
`scenarios`: all stories of both versions. It covers the 72 cases of
[certification.md](../../certification.md) and the 191 cases of
[certification-ocpp-2.0.1.md](../../certification-ocpp-2.0.1.md). The same CI
run passed `TestEngineKeepsSocketWhileCoreRestarts` and
`TestEngineKeepsSessionState`.

## Run 18f4795d636bb9d2

The `Rig engine` workflow ran it by hand, with the `stories` input set to
all 82 story paths. The two new ones renew the certificate of a station: the
reference CSMS signs it with the root certificate of the rig. The programs
are the ones that an earlier [draft PICS](../../pics-ocpp-1.6.md) named. The same
CI run passed `TestEngineKeepsSocketWhileCoreRestarts` and
`TestEngineKeepsSessionState`.

`octane compare` against the CitrineOS run 18f4793b537596dd reports the lines of
the runs before, and the two renewal stories, which CitrineOS skips.

## Run 18f478b684333c9c

The `Rig engine` workflow ran it by hand, with the `stories` input set to
all 80 story paths. The new one connects with security profile 3. The same
CI run passed `TestEngineKeepsSocketWhileCoreRestarts` and
`TestEngineKeepsSessionState`.

In the CitrineOS run 18f4789e9f95be02 the station connects with security
profile 3 too, but that story fails there: the two ECDSA cipher suites are
missing (D-005).

## Run 18f477816bcf2617

The `Rig engine` workflow ran it by hand, with the `stories` input set to
all 79 story paths. The five new ones are the Smart Charging cases. The same
CI run passed `TestEngineKeepsSocketWhileCoreRestarts` and
`TestEngineKeepsSessionState`.

`octane compare` against the CitrineOS run 18f4776554cd8280 finds no
difference in the Smart Charging stories: both send the same charging
profiles. The other lines are the ones of run 18f45a78d54cb295 below.

## Run 18f46b007f8bab69

The `Rig engine` workflow ran it by hand, with the `stories` input set to
all 74 story paths. The core asks for its API token (engine ADR 0034), and
the reference CSMS and the control adapter send it. The first draft PICS
named this core. The same CI run passed
`TestEngineKeepsSocketWhileCoreRestarts` and `TestEngineKeepsSessionState`.

`octane compare` against the CitrineOS run 18f45a6f991901e6 reports the same
lines as for run 18f45a78d54cb295 below.

## Run 18f45b6178235d7d

The `Rig engine` workflow ran it by hand, with the `stories` input set to
all 74 story paths. The same CI run passed
`TestEngineKeepsSocketWhileCoreRestarts` and `TestEngineKeepsSessionState`.

`octane compare` against the CitrineOS run 18f45a6f991901e6 reports the same
lines as for run 18f45a78d54cb295 below.

## Run 18f45a78d54cb295

The `Rig engine` workflow ran it by hand, with the `stories` input set to
all 74 story paths. The stations connect with security profiles 0, 1 and 2.
The password of the run is not in the files: Octane writes `***`.

`octane compare` against the CitrineOS run 18f45a6f991901e6 (same stories,
same Octane commit) finds no new difference in the messages that both
send. D-001 and the empty `key` list of `configuration_get_accepted` are
still there. The other lines are stories without a CitrineOS record:

- 15 stories that CitrineOS skips, because it has no endpoint for the
  command.
- 5 security stories that CitrineOS fails (D-004 to D-007 in
  [discrepancies.md](../../discrepancies.md)).

An earlier run of the day, 51698403773, failed in 15 stories that did not
register their station. The core refuses an unknown station with HTTP 404.
The stories register it since Octane edcab15, so that run is not recorded.

## Run 18f455dd03461d84

The `Rig engine` workflow ran it by hand, with the `stories` input set to
the 62 story paths. The core keeps its stations, connections, sessions,
transactions and events in PostgreSQL.

`octane compare` against the CitrineOS run 18f4564aa0d18996 (same 62
stories, same Octane commit) finds no new difference in the messages. The
two known ones are still there: D-001, and the empty `key` list of
`configuration_get_accepted` (see the run below). The other lines are
stories without a CitrineOS record:

- 10 reservation stories that CitrineOS skips, because it has no OCPP 1.6
  endpoint for ReserveNow and CancelReservation.
- 4 local list stories where CitrineOS refuses the operator's request
  ([certification.md](../../certification.md), "Notes on single cases").

## Run 18f35d75fc4cf83f

The `Rig engine` workflow ran it by hand, with the `stories` input set to
the 36 story paths and `tests` set to `TestEngineStoriesPass`. The images
were built from the compose git contexts. The files are copied from the
CI log, where `rig/run.sh` prints them. Every story that ran carries its
wire trace.

The one failure is in the story, not the engine:
`connector_reservation_faulted` has no operator step, so nothing asks the
CSMS to send ReserveNow, and its dependent story is skipped.

`octane compare` against the CitrineOS run 18f35d6e808fbf66 (same 36
stories, same Octane commit) finds two differences:

- `datatransfer_vendor_unknown`: CitrineOS answers `Rejected`, the engine
  `UnknownVendorId`, as section 4.3 requires (D-001).
- `configuration_get_accepted`: CitrineOS sends GetConfiguration with
  `"key": []`, the engine with no `key`. Both ask for the same thing. The
  field is optional (section 6.23), and section 5.8 says: "If the list of
  keys in the request PDU is empty or missing (it is optional), the Charge
  Point SHALL return a list of all configuration settings in
  GetConfiguration.conf."

Every other story has the same status, the same message sequence and the
same payloads once the free values are removed.

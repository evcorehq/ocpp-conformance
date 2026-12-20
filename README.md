# ocpp-conformance

The conformance kit of the EVCore OCPP engine. It checks a Central System
(CSMS) against the OCPP spec, with [Octane](https://github.com/evcorehq/octane)
stories as the test tool and CitrineOS as the behaviour baseline.

## What is here

| File | What it holds |
| --- | --- |
| [certification.md](certification.md) | The certification map: each OCPP 1.6 certification test case id for a Central System, its profile, the Octane story that covers it, and its result against CitrineOS and against the engine |
| [discrepancies.md](discrepancies.md) | The discrepancy log: every place where CitrineOS or the engine breaks the spec, and the rule that tells a simple discrepancy from a complex one |
| [rig/](rig/README.md) | The rig: one compose file per target, and the script that runs Octane stories against a target |
| [control/](control/doc.go) | Go package that serves Octane's control contract for any CSMS, given a CSMS-specific target |
| [citrineos/](citrineos/doc.go) | The CitrineOS v2.1.0 target of the control contract, through CitrineOS's public REST and GraphQL APIs |
| [cmd/citrineos-adapter/](cmd/citrineos-adapter/main.go) | The control adapter program for CitrineOS; the rig runs it next to CitrineOS |
| [results/](results/) | Recorded Octane run reports, one folder per target |

Still to come: the engine target with its control adapter, and the draft
PICS.

## Run the rig

```sh
make rig-citrineos
```

This starts CitrineOS v2.1.0, runs Octane's `station_boot_accepted` story
against it, and stores the report in `results/citrineos-v2.1.0/`. The
[rig README](rig/README.md) has the detail.

## Rules

- The certification map lists test case ids only. No test case title or
  text is copied: the test case documents belong to the Open Charge
  Alliance.
- CitrineOS code is never changed. A gap goes into the discrepancy log.

# ocpp-conformance

The conformance kit of the EVCore OCPP engine. It checks a Central System
(CSMS) against the OCPP spec, with [Octane](https://github.com/evcorehq/octane)
stories as the test tool and CitrineOS as the behaviour baseline.

## What is here

| File | What it holds |
| --- | --- |
| [certification.md](certification.md) | The certification map: each OCPP 1.6 certification test case id for a Central System, its profile, the Octane story that covers it, and its result against CitrineOS and against the engine |
| [discrepancies.md](discrepancies.md) | The discrepancy log: every place where CitrineOS or the engine breaks the spec, and the rule that tells a simple discrepancy from a complex one |

Still to come: the rig (one compose file per target), the control adapters
(one per CSMS), the recorded CitrineOS results and the draft PICS.

## Rules

- The certification map lists test case ids only. No test case title or
  text is copied: the test case documents belong to the Open Charge
  Alliance.
- CitrineOS code is never changed. A gap goes into the discrepancy log.

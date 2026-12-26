# Results

This folder holds the recorded Octane runs, one folder for each target:
[citrineos-v2.1.0](citrineos-v2.1.0/README.md) and [engine](engine/README.md).

## Octane score

`octane score` gives a CSMS one score from 0 to 1000 for each OCPP version, and
a grade from A to E. ADR 0034 in Octane has the formula. The score is no
certification.

These are the scores of 26 December 2026, with formula version 1 and Octane
6d0ec7b. Each comes from three runs. A story passes only when it passed in all
three.

| Target | OCPP version | Score | Grade | Could reach | Range |
| --- | --- | --- | --- | --- | --- |
| Engine | 1.6 | 1000 | A | 1000 | 1000 |
| Engine | 2.0.1 | 1000 | A | 1000 | 1000 |
| Engine | 2.1 | 1000 | A | 1000 | 1000 |
| CitrineOS v2.1.0 | 1.6 | 677 | C | 724 | 550 to 785 |
| CitrineOS v2.1.0 | 2.0.1 | 930 | A | 930 | 902 to 955 |
| CitrineOS v2.1.0 | 2.1 | 584 | D | 801 | 518 to 649 |

"Could reach" is the score if every story that was skipped passed. The range
holds 95% of the scores when the weights of the formula change by up to 50%.

The engine is written against these stories, so its 1000 shows that it passes
all of them. It says nothing about what the stories do not check.

The 2.1 score of CitrineOS is somewhat low because of the rig. Six stories fail
although CitrineOS breaks no rule: five need a certificate provider for ISO
15118, and one needs a real VAT number. If all six passed, the score would be
608, grade C.

In OCPP 1.6, CitrineOS offers no command for reservations, certificates and the
security log. These areas are out of scope and do not count in the score.

## Certificates

The mandatory cases that passed, out of all mandatory cases. "Ready" in `octane
score` means all of them.

| Certificate | CitrineOS 1.6 | CitrineOS 2.0.1 | CitrineOS 2.1 |
| --- | --- | --- | --- |
| Core | 36 of 51 | 103 of 104 | 109 of 114 |
| Advanced Security | 0 of 3 | 3 of 4 | 4 of 5 |
| Smart Charging | 5 of 5 | 4 of 21 | 4 of 27 |
| ISO 15118 Support | - | - | 9 of 25 |
| Bidirectional Power Transfer | - | - | 0 of 5 |
| DER Control | - | - | 0 of 2 |

The engine passes every mandatory case.

To check these numbers, `octane score` also rated CitrineOS v1.5.1, which has an
official certificate for OCPP 2.0.1 Core and Advanced Security. It agrees apart
from two cases: see the [rig README](../rig/README.md). CitrineOS v2.1.0 misses
the same two (D-005 in [discrepancies.md](../discrepancies.md)).

## Get the same numbers

```sh
cd results/citrineos-v2.1.0
octane score --certificates ../../certificates.json \
  18f4b5b18a2d3663 18f4b5b090fce77c 18f4b5b47f32e5e5 \
  18f4b5b1cfaf6a2d 18f4b5b6de78ffcb 18f4b5bb1e4f7aac
```

[engine/README.md](engine/README.md) names the six runs of the engine.

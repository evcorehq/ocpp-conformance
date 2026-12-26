# Results

This folder holds the recorded Octane runs, one folder for each target:
[citrineos-v2.1.0](citrineos-v2.1.0/README.md) and [engine](engine/README.md).

## Octane score

`octane score` gives a CSMS one score from 0 to 1000 for each OCPP version, and
a grade from A to E. ADR 0034 in Octane has the formula. The score is no
certification.

These are the scores of 26 December 2026, with formula version 1 and Octane
d6ee30a. Each comes from three runs. A story passes only when it passed in all
three.

| Target | OCPP version | Score | Grade | Could reach | Range |
| --- | --- | --- | --- | --- | --- |
| Engine | 1.6 | 1000 | A | 1000 | 1000 |
| Engine | 2.0.1 | 1000 | A | 1000 | 1000 |
| Engine | 2.1 | 1000 | A | 1000 | 1000 |
| CitrineOS v2.1.0 | 1.6 | 761 | B | 793 | 660 to 845 |
| CitrineOS v2.1.0 | 2.0.1 | 944 | A | 944 | 919 to 966 |
| CitrineOS v2.1.0 | 2.1 | 614 | C | 836 | 547 to 681 |

"Could reach" is the score if every story that was skipped passed. The range
holds 95% of the scores when the weights of the formula change by up to 50%.

The engine is written against these stories, so its 1000 shows that it passes
all of them. It says nothing about what the stories do not check.

The scores before these were 677, 930 and 584. CitrineOS did not change, but the
rig did: it now has a second port with an ECDSA certificate, a contract
certificate provider for ISO 15118 and a real VAT number. At the same time the
stories ask for more proof (Octane ADR 0040 and ADR 0041).

The OCPP 1.6 score depends on the order of the stories. TC_086 and TC_087 pass
here because earlier stories made CitrineOS know the connector. In a run that
starts with them they fail (D-025 in [discrepancies.md](../discrepancies.md)).

In OCPP 1.6, CitrineOS offers no command for reservations, certificates and the
security log. These areas are out of scope and do not count in the score.

## Certificates

The mandatory cases that passed, out of all mandatory cases. "Ready" in `octane
score` means all of them.

| Certificate | CitrineOS 1.6 | CitrineOS 2.0.1 | CitrineOS 2.1 |
| --- | --- | --- | --- |
| Core | 37 of 51 | 104 of 104 | 110 of 114 |
| Advanced Security | 1 of 3 | 4 of 4 | 5 of 5 |
| Smart Charging | 5 of 5 | 4 of 21 | 4 of 27 |
| ISO 15118 Support | - | - | 13 of 25 |
| Bidirectional Power Transfer | - | - | 0 of 5 |
| DER Control | - | - | 0 of 2 |

The engine passes every mandatory case.

To check these numbers, `octane score` also rated CitrineOS v1.5.1, which has an
official certificate for OCPP 2.0.1 Core and Advanced Security. It agrees apart
from one case, TC_A_08: that version accepts the certificate of another station.
See the [rig README](../rig/README.md).

## Get the same numbers

```sh
cd results/citrineos-v2.1.0
octane score --certificates ../../certificates.json \
  18f4df70e07a075f 18f4df782bd5eda8 18f4df75f21c4d74 \
  18f4df729328ab6f 18f4df7926202482 18f4df83154ec94d
```

[engine/README.md](engine/README.md) names the six runs of the engine.

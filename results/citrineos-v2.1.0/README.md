# CitrineOS v2.1.0 results

Recorded Octane run reports against CitrineOS v2.1.0. Each run is one
folder, named by its Octane run id, with `octane.json` and `output.xml`.

`make rig-citrineos` writes a new folder here. Git ignores these folders,
so a local run is never committed by accident. A recorded run is added by
pull request with `git add -f`, with the Octane commit it used
(`rig/octane.commit`).

## Recorded runs

| Run id | Octane commit | Stories | Result | Source |
| --- | --- | --- | --- | --- |
| [18f30831c8b1d1e7](18f30831c8b1d1e7/) | be21b79 | `station_connection_established`, `boot_sequence_accepted` | 2 passed | [CI run 50660135171](https://github.com/evcorehq/ocpp-conformance/actions/runs/50660135171) |
| [18f347c0edb58423](18f347c0edb58423/) | octane#23 (84e16c4), #27 (80baa9c) and #29 (bf7cc2f), merged locally | the 13 new stories for TC_007, 017_2, 023_1-3, 024, 026, 032_1, 037_1, 037_3, 039, 064 and 088 in [certification.md](../../certification.md) | 12 passed, 1 failed (`datatransfer_vendor_unknown`, D-001) | Local run: the rig compose file, a fresh database and the control adapter; CitrineOS image built from citrineos-core 4fd7599 with its `deploy.Dockerfile`, because the cloud proxy blocks ghcr.io blobs |
| [18f35d6e808fbf66](18f35d6e808fbf66/) | dcbc78b (`rig/octane.commit`) | the 36 stories of the engine run [18f35d75fc4cf83f](../engine/README.md), with wire traces | 33 passed, 2 failed (`datatransfer_vendor_unknown`, D-001; `connector_reservation_faulted`, no operator step), 1 skipped (`connector_cancelreservation_accepted`) | Local run on 2026-12-21, made the same way as 18f347c0edb58423 |
| [18f4564aa0d18996](18f4564aa0d18996/) | 246626e (`rig/octane.commit`) | the 62 stories of the engine run [18f455dd03461d84](../engine/README.md) | 47 passed, 5 failed (`datatransfer_vendor_unknown`, D-001; four `locallist_*` stories, refused before CitrineOS sent the command), 10 skipped (reservations: no endpoint) | [CI run 51690674078](https://github.com/evcorehq/ocpp-conformance/actions/runs/51690674078) |
| [18f45a6f991901e6](18f45a6f991901e6/) | f92edfd (`rig/octane.commit`) | all 74 stories, with security profiles 1 and 2, as in the engine run [18f45a78d54cb295](../engine/README.md) | 53 passed, 6 failed (D-001 and D-004 to D-007), 15 skipped (10 reservations and 5 certificate and log stories: no endpoint) | [CI run 51700530189](https://github.com/evcorehq/ocpp-conformance/actions/runs/51700530189) |
| [18f4776554cd8280](18f4776554cd8280/) | 21b2004 (`rig/octane.commit`) | all 79 stories, the 5 of Smart Charging included, as in the engine run [18f477816bcf2617](../engine/README.md) | 58 passed, 6 failed (D-001 and D-004 to D-007), 15 skipped (no endpoint) | [CI run 51768065951](https://github.com/evcorehq/ocpp-conformance/actions/runs/51768065951) |
| [18f4789e9f95be02](18f4789e9f95be02/) | 0e36ef0 (`rig/octane.commit`) | the same 79 stories and `station_clientcertificate_accepted` | 58 passed, 7 failed (D-001 and D-004 to D-007), 15 skipped (no endpoint) | [CI run 51770829788](https://github.com/evcorehq/ocpp-conformance/actions/runs/51770829788) |
| [18f4793b537596dd](18f4793b537596dd/) | aea864d (`rig/octane.commit`) | all 82 stories, `certificate_renew_accepted` and `certificate_renew_rejected` included | 58 passed, 7 failed (D-001 and D-004 to D-007), 17 skipped (no endpoint) | [CI run 51772295185](https://github.com/evcorehq/ocpp-conformance/actions/runs/51772295185) |
| [18f49295510c2500](18f49295510c2500/) | 6867127 (`rig/octane.commit`) | all 264 stories, 82 of OCPP 1.6 and 182 of OCPP 2.0.1, as in the engine run [18f492b7a91418be](../engine/README.md) | 230 passed, 17 failed (D-001, D-004 to D-007 and D-009 to D-012; `stationcertificate_renew_accepted` and `stationcertificate_renew_rejected`: no certificate came), 17 skipped (no endpoint) | [CI run 51829097678](https://github.com/evcorehq/ocpp-conformance/actions/runs/51829097678) |
| [18f4a0dc034b0ca1](18f4a0dc034b0ca1/) | 4d6de70 (`rig/octane.commit`) | the 367 stories of OCPP 2.0.1 and OCPP 2.1, as in the engine run [18f4a0fc618b9c3b](../engine/README.md) | 342 passed, 25 failed (D-005, D-007 and D-009 to D-013; the five `stationcertificate_renew_*` stories: no certificate came; five local list stories of OCPP 2.1: the run used the same list versions twice) | [CI run 51859697724](https://github.com/evcorehq/ocpp-conformance/actions/runs/51859697724) |
| [18f4a34fb60a7383](18f4a34fb60a7383/) | cfc0671 (`rig/octane.commit`) | the 435 of OCPP 1.6 and OCPP 2.0.1, and the runs of the latter in OCPP 2.1, as in the engine run [18f4a372a8af121c](../engine/README.md) | 393 passed, 25 failed (D-001, D-004 to D-007 and D-009 to D-011; the four `stationcertificate_renew_*` stories: no certificate came), 17 skipped (no endpoint) | [CI run 51864761543](https://github.com/evcorehq/ocpp-conformance/actions/runs/51864761543) |
| [18f4a5525977fe29](18f4a5525977fe29/) | 00b8b25 (`rig/octane.commit`) | the 137 that only OCPP 2.1 has, with the prerequisites, as in the engine run [18f4a564505939b5](../engine/README.md) | 38 passed, 65 failed (55 for D-012 to D-021; [certification-ocpp-2.1.md](../../certification-ocpp-2.1.md) gives the reason of the other 10), 34 skipped (no endpoint, or no API for the step) | [CI run 51868633027](https://github.com/evcorehq/ocpp-conformance/actions/runs/51868633027) |

The files of a recorded run are copied from the CI log, where
`rig/run.sh` prints them.

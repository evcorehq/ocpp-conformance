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
| [18f35c8a78d5058e](18f35c8a78d5058e/) | master 1e3453e with octane#23 (10485b3) and #31 (c482297) merged locally | the 32 stories of the engine run [18f35c399d8ac2b6](../engine/README.md) and the full stories for TC_010, TC_011_1, TC_011_2 and TC_019_2, 36 in all | 33 passed, 2 failed (`datatransfer_vendor_unknown`, D-001; `connector_reservation_faulted`, no operator step), 1 skipped (`connector_cancelreservation_accepted`) | Local run on 2026-12-21, made the same way as 18f347c0edb58423 |
| [18f35d622aa77f47](18f35d622aa77f47/) | master dcbc78b (`rig/octane.commit`) | the 13 stories for TC_007, 017_2, 023_1-3, 024, 026, 032_1, 037_1, 037_3, 039, 064 and 088, with `station_connection_established` and `station_boot_accepted` | 14 passed, 1 failed (`datatransfer_vendor_unknown`, D-001) | Local run on 2026-12-21, made the same way as 18f347c0edb58423 |

The files of a recorded run are copied from the CI log, where
`rig/run.sh` prints them.

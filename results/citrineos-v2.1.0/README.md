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

The files of a recorded run are copied from the CI log, where
`rig/run.sh` prints them.

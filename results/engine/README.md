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
| [18f35c399d8ac2b6](18f35c399d8ac2b6/) | gateway e00d8f7, core 42ac81f, reference CSMS a21519a | master 1e3453e with octane#23 (10485b3) and #31 (c482297) merged locally | the 31 stories of [certification.md](../../certification.md) and their prerequisites, 32 in all | 30 passed, 1 failed (`connector_reservation_faulted`), 1 skipped (`connector_cancelreservation_accepted`) | Local run on 2026-12-21 |

## How run 18f35c399d8ac2b6 was made

The rig compose file at main, with a fresh database, the control adapter
of this repository and the binaries of the pinned commits. The cloud
container cannot build the images from the git contexts (its proxy breaks
the module downloads inside `docker build`), so each program was built on
the host with `go build` and copied into a distroless image. Octane ran
with `rig/octane.yml`, `--csms-endpoint ws://localhost:9000` and
`--control-endpoint http://localhost:8100`.

`rig/octane.commit` was not used: the ten stories of octane#23 and the
stories of #31 were not on Octane `master` yet. Record the next run with
`make rig-engine` once they are.

The one failure is in the story, not the engine:
`connector_reservation_faulted` has no operator step, so nothing asks the
CSMS to send ReserveNow, and its dependent story is skipped.

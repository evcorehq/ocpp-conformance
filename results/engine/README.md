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
| [18f35d75fc4cf83f](18f35d75fc4cf83f/) | gateway e00d8f7, core 42ac81f, reference CSMS a21519a | dcbc78b (`rig/octane.commit`) | the stories of [certification.md](../../certification.md), the four full stories of octane#31, `transaction_remotestart_accepted` and the prerequisites: 36 in all | 34 passed, 1 failed (`connector_reservation_faulted`), 1 skipped (`connector_cancelreservation_accepted`) | [CI run 50886872349](https://github.com/evcorehq/ocpp-conformance/actions/runs/50886872349) |
| [18f455dd03461d84](18f455dd03461d84/) | gateway 679b125, core 160f377, reference CSMS 1697d94 | 246626e (`rig/octane.commit`) | the 36 stories of the first run and the 26 new stories for local list, reservations, diagnostics, trigger and refused commands: 62 in all | 62 passed | [CI run 51689522384](https://github.com/evcorehq/ocpp-conformance/actions/runs/51689522384) |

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

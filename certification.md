# Certification map: OCPP 1.6

This file maps each OCPP 1.6 certification test case for a Central System
to the Octane story that covers it, and records its result against
CitrineOS and against the engine.

It lists test case ids only. It copies no test case title and no test case
text: the test case documents belong to the Open Charge Alliance. Octane
stories never name a test case id (Octane ADR 0014), so this file is the
only place that links the two.

## Source

The ids, profiles and requirement levels come from Appendix C, column
"Conf. test for Central System", of
[OCPP 1.6 Test Procedure & Test Plans](https://github.com/aasanchez/ocpp.md/blob/main/certification/test-plans-ocpp-16.md#appendix-c-list-of-conformance-tests)
(v2.4.1), at aasanchez/ocpp.md commit `27ff505`. Read the condition of a
conditional case there.

## Summary

| Profile | M | O | C | Total |
| --- | --- | --- | --- | --- |
| Core | 51 | 12 | 1 | 64 |
| Smart Charging | 5 | 0 | 0 | 5 |
| Advanced Security | 3 | 0 | 0 | 3 |
| All | 59 | 12 | 1 | 72 |

A full 1.6 certificate needs all three profiles. The Core certificate is
wider than the Core feature profile: it also holds basic authentication,
TLS, the Security Whitepaper messages, local list, reservation, diagnostics
and remote trigger.

## Columns

| Column | Meaning |
| --- | --- |
| Test case | The test case id, as in the source |
| Profile | The certification profile: Core, Smart Charging or Advanced Security |
| Mandatory | M: mandatory. O: optional. C: conditional; the condition is in the source |
| Story | The id of the Octane story that covers the case, or `-` when none exists yet. "(partial)" means the story checks only part of the message sequence; [Partial coverage](#partial-coverage) says what is missing |
| CitrineOS | The result of the story against the pinned CitrineOS (v2.1.0) |
| Engine | The result of the story against the engine |

## Status values

| Status | Meaning |
| --- | --- |
| not started | No story covers the case yet |
| story written | A story exists, but it has not run against this target |
| passes | The story passes against this target. A row marked "(partial)" never reaches "passes" |
| fails | The story fails against this target |
| discrepancy | The target breaks the spec; the entry in [discrepancies.md](discrepancies.md) says how |
| not claimed | An optional or conditional case that the engine does not claim in its PICS |
| passes, not compared | Engine only: the story passes, but the run is not yet shown to be equivalent to a CitrineOS record (see below) |

For the engine, "passes" also means the result is equivalent to the
CitrineOS record: the same story result, the same message sequence, and
equal payloads once the free values are removed (message ids, timestamps,
transaction ids and intervals).

The engine run [18f35c399d8ac2b6](results/engine/README.md) passes the story of
30 of the 31 cases that have one; TC_051 fails. Two things keep the engine rows
at "passes, not compared". First, most stories have no CitrineOS record yet.
Second, Octane reports carry no wire trace (`tracePresent` is false), so `octane
compare` checks the story status only, not the message sequence.

## Core

| Test case | Profile | Mandatory | Story | CitrineOS | Engine |
| --- | --- | --- | --- | --- | --- |
| TC_001 | Core | M | `boot_sequence_accepted` | passes | passes, not compared |
| TC_003 | Core | M | `transaction_pluginfirst_accepted` | story written | passes, not compared |
| TC_004_1 | Core | M | `transaction_identificationfirst_accepted` | story written | passes, not compared |
| TC_004_2 | Core | M | `transaction_identificationfirst_connection_timeout_available` | story written | passes, not compared |
| TC_005_1 | Core | M | `transaction_evside_disconnect_true_true` | story written | passes, not compared |
| TC_007 | Core | M | `transaction_cachedidtag_accepted` | passes | passes, not compared |
| TC_061 | Core | M | `cache_clear_accepted` | story written | passes, not compared |
| TC_010 | Core | M | `transaction_remotestart_pluginfirst_accepted` | story written | story written |
| TC_011_1 | Core | M | `transaction_remotestart_remotefirst_accepted` | story written | story written |
| TC_011_2 | Core | M | `transaction_remotestart_connection_timeout_available` | story written | story written |
| TC_012 | Core | M | `transaction_remotestop_accepted` | story written | passes, not compared |
| TC_013 | Core | M | `station_reset_hard_accepted` | story written | passes, not compared |
| TC_014 | Core | M | `station_reset_soft_accepted` | story written | passes, not compared |
| TC_017_1 | Core | M | `connector_unlock_accepted` | story written | passes, not compared |
| TC_017_2 | Core | M | `connector_unlock_notsupported` | passes | passes, not compared |
| TC_019_1 | Core | M | `configuration_get_accepted` | story written | passes, not compared |
| TC_019_2 | Core | M | `configuration_getkey_accepted` | story written | story written |
| TC_021 | Core | M | `configuration_change_accepted` | story written | passes, not compared |
| TC_023_1 | Core | M | `authorize_idtag_invalid` | passes | passes, not compared |
| TC_023_2 | Core | M | `authorize_idtag_expired` | passes | passes, not compared |
| TC_023_3 | Core | M | `authorize_idtag_blocked` | passes | passes, not compared |
| TC_024 | Core | M | `connector_lock_faulted` | passes | passes, not compared |
| TC_043_1 | Core | O | - | not started | not started |
| TC_042_1 | Core | O | - | not started | not started |
| TC_026 | Core | M | `transaction_remotestart_rejected` | passes | passes, not compared |
| TC_028 | Core | O | - | not started | not started |
| TC_030 | Core | M | `connector_unlock_failed` | story written | passes, not compared |
| TC_031 | Core | O | - | not started | not started |
| TC_032_1 | Core | M | `transaction_powerloss_stopped` | passes | passes, not compared |
| TC_037_1 | Core | M | `transaction_offlinestart_accepted` | passes | passes, not compared |
| TC_037_3 | Core | M | `transaction_offlinestart_deauthorized` | passes | passes, not compared |
| TC_039 | Core | M | `transaction_offline_accepted` | passes | passes, not compared |
| TC_040_1 | Core | O | - | not started | not started |
| TC_040_2 | Core | O | - | not started | not started |
| TC_045_1 | Core | M | - | not started | not started |
| TC_045_2 | Core | O | - | not started | not started |
| TC_054 | Core | M | - | not started | not started |
| TC_055 | Core | O | - | not started | not started |
| TC_073 | Core | M | - | not started | not started |
| TC_075_1 | Core | M | - | not started | not started |
| TC_075_2 | Core | M | - | not started | not started |
| TC_076 | Core | M | - | not started | not started |
| TC_078 | Core | M | - | not started | not started |
| TC_079 | Core | M | - | not started | not started |
| TC_080 | Core | M | - | not started | not started |
| TC_081 | Core | M | - | not started | not started |
| TC_083 | Core | C | - | not started | not started |
| TC_085 | Core | M | - | not started | not started |
| TC_086 | Core | M | - | not started | not started |
| TC_088 | Core | M | `station_subprotocol_negotiated` | passes | passes, not compared |
| TC_064 | Core | M | `datatransfer_vendor_unknown` | discrepancy | passes, not compared |
| TC_042_2 | Core | M | - | not started | not started |
| TC_043_3 | Core | M | - | not started | not started |
| TC_043_4 | Core | M | - | not started | not started |
| TC_043_5 | Core | M | - | not started | not started |
| TC_046 | Core | M | - | not started | not started |
| TC_047 | Core | M | - | not started | not started |
| TC_048_2 | Core | O | - | not started | not started |
| TC_048_3 | Core | O | - | not started | not started |
| TC_048_4 | Core | M | - | not started | not started |
| TC_049 | Core | M | - | not started | not started |
| TC_051 | Core | M | `connector_cancelreservation_accepted` (partial) | story written | fails |
| TC_052 | Core | O | - | not started | not started |
| TC_053 | Core | O | - | not started | not started |

## Smart Charging

| Test case | Profile | Mandatory | Story | CitrineOS | Engine |
| --- | --- | --- | --- | --- | --- |
| TC_056 | Smart Charging | M | - | not started | not started |
| TC_057 | Smart Charging | M | - | not started | not started |
| TC_066 | Smart Charging | M | - | not started | not started |
| TC_067 | Smart Charging | M | - | not started | not started |
| TC_059 | Smart Charging | M | - | not started | not started |

## Advanced Security

| Test case | Profile | Mandatory | Story | CitrineOS | Engine |
| --- | --- | --- | --- | --- | --- |
| TC_074 | Advanced Security | M | - | not started | not started |
| TC_077 | Advanced Security | M | - | not started | not started |
| TC_087 | Advanced Security | M | - | not started | not started |

## Notes on single cases

- The 13 stories for TC_007, TC_017_2, TC_023_1-3, TC_024, TC_026,
  TC_032_1, TC_037_1, TC_037_3, TC_039, TC_064 and TC_088 are on Octane
  `master` (octane#23, octane#27 and octane#29).
- The offline cases (TC_037_1, TC_037_3, TC_039) and the power-loss case
  (TC_032_1) stay in the wire tier. The story drops the WebSocket and
  reconnects, then sends the frames the station queued. OCPP 1.6 section
  3.7 says the Central System cannot tell a queued message from a new one,
  so no charger behaviour is needed.
- TC_051: the prerequisite story `connector_reservation_faulted` has no
  operator step, so nothing asks the CSMS to send ReserveNow. It fails
  against the engine, and `connector_cancelreservation_accepted` is
  skipped.
- TC_064: section 4.3 says an unknown vendorId SHALL get `UnknownVendorId`,
  and the story checks that. CitrineOS v2.1.0 answers `Rejected`
  ([D-001](discrepancies.md)).
- Run `18f347c0edb58423`
  ([results/citrineos-v2.1.0/18f347c0edb58423/](results/citrineos-v2.1.0/18f347c0edb58423/))
  ran these 13 stories from the open Octane PRs: 12 passed and
  `datatransfer_vendor_unknown` failed.
- Run `18f35d622aa77f47`
  ([results/citrineos-v2.1.0/18f35d622aa77f47/](results/citrineos-v2.1.0/18f35d622aa77f47/))
  re-ran these 13 stories at Octane `master` dcbc78b, the commit in
  `rig/octane.commit`, with the helpers `station_connection_established`
  and `station_boot_accepted`. 14 of 15 passed;
  `datatransfer_vendor_unknown` failed (D-001). The CitrineOS column of
  the other 12 cases is now "passes".
- Run `18f35c8a78d5058e`
  ([results/citrineos-v2.1.0/18f35c8a78d5058e/](results/citrineos-v2.1.0/18f35c8a78d5058e/))
  ran the 32 stories of the engine run `18f35c399d8ac2b6` and the four
  full stories for TC_010, TC_011_1, TC_011_2 and TC_019_2, 36 in all, from
  Octane `master` 1e3453e with octane#23 and octane#31 merged locally. 33
  passed. `datatransfer_vendor_unknown` failed (D-001),
  `connector_reservation_faulted` failed (no operator step, see TC_051) and
  `connector_cancelreservation_accepted` was skipped. Every other story
  of the table passes against CitrineOS v2.1.0. The CitrineOS column
  moves to "passes" after the same run at the merged Octane commit in
  `rig/octane.commit`.
- The engine run `18f35c399d8ac2b6` ran `transaction_remotestart_accepted`
  and `configuration_get_accepted` for TC_010, TC_011_1, TC_011_2 and
  TC_019_2, before the full stories existed. Those four engine cells stay
  "story written" until the engine runs the full stories.

## Partial coverage

A partial story checks the CSMS side of one exchange, but not every exchange
of the case. Each line names, by OCPP 1.6 section, what a full story must
also exercise. A partial row stays "story written" until a story covers the
case fully.

| Story | Test cases | Spec sections a full story must also exercise |
| --- | --- | --- |
| `connector_cancelreservation_accepted` | TC_051 | 5.13 Reserve Now, 5.1 Cancel Reservation, 4.9 Status Notification, 3.11 Reservations |

`configuration_change_accepted` covers TC_021 fully when it runs with a
configuration key that section 9 defines as writable, and a valid value for
it.

## Stories with no test case

These Octane stories cover no certification test case for a Central
System. They stay useful as building blocks or as spec checks.

| Story | Why no test case |
| --- | --- |
| `station_connection_established` | Building block: the WebSocket connection only |
| `station_boot_accepted` | Building block: `boot_sequence_accepted` covers the boot case |
| `connector_status_available` | Building block: one StatusNotification |
| `meter_values_periodic_accepted` | No Central System case exercises it |
| `transaction_stop_accepted` | No Central System case exercises it |
| `connector_availability_operative` | No Central System case exercises it |
| `connector_availability_inoperative` | No Central System case exercises it |
| `connector_reservation_faulted` | No Central System case exercises it |
| `transaction_remotestart_accepted` | Building block: the full stories for TC_010, TC_011_1 and TC_011_2 add the steps after RemoteStartTransaction |

## How to update this file

1. Pick the next case that is "not started".
2. Find the spec sections it exercises, and write or reuse the Octane
   story from the spec text.
3. Put the story id in the Story column.
4. Run the story against CitrineOS through the rig, and set the CitrineOS
   column.
5. Run it against the engine, and set the Engine column.
6. Log any difference between the spec and a target in
   [discrepancies.md](discrepancies.md), and set that column to
   "discrepancy".
7. Update the Summary only when the source changes.

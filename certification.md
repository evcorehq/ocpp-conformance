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
| passes | The story passes against this target |
| fails | The story fails against this target |
| discrepancy | The target breaks the spec; the entry in [discrepancies.md](discrepancies.md) says how |
| not claimed | An optional or conditional case that the engine does not claim in its PICS |

For the engine, "passes" also means the result is equivalent to the
CitrineOS record: the same story result, the same message sequence, and
equal payloads once the free values are removed (message ids, timestamps,
transaction ids and intervals).

## Core

| Test case | Profile | Mandatory | Story | CitrineOS | Engine |
| --- | --- | --- | --- | --- | --- |
| TC_001 | Core | M | `boot_sequence_accepted` | story written | story written |
| TC_003 | Core | M | `transaction_pluginfirst_accepted` | story written | story written |
| TC_004_1 | Core | M | `transaction_identificationfirst_accepted` | story written | story written |
| TC_004_2 | Core | M | `transaction_identificationfirst_connection_timeout_available` | story written | story written |
| TC_005_1 | Core | M | `transaction_evside_disconnect_true_true` | story written | story written |
| TC_007 | Core | M | - | not started | not started |
| TC_061 | Core | M | `cache_clear_accepted` | story written | story written |
| TC_010 | Core | M | `transaction_remotestart_accepted` (partial) | story written | story written |
| TC_011_1 | Core | M | `transaction_remotestart_accepted` (partial) | story written | story written |
| TC_011_2 | Core | M | `transaction_remotestart_accepted` (partial) | story written | story written |
| TC_012 | Core | M | `transaction_remotestop_accepted` (partial) | story written | story written |
| TC_013 | Core | M | `station_reset_hard_accepted` (partial) | story written | story written |
| TC_014 | Core | M | `station_reset_soft_accepted` (partial) | story written | story written |
| TC_017_1 | Core | M | `connector_unlock_accepted` | story written | story written |
| TC_017_2 | Core | M | - | not started | not started |
| TC_019_1 | Core | M | `configuration_get_accepted` (partial) | story written | story written |
| TC_019_2 | Core | M | - | not started | not started |
| TC_021 | Core | M | `configuration_change_accepted` | story written | story written |
| TC_023_1 | Core | M | - | not started | not started |
| TC_023_2 | Core | M | - | not started | not started |
| TC_023_3 | Core | M | - | not started | not started |
| TC_024 | Core | M | - | not started | not started |
| TC_043_1 | Core | O | - | not started | not started |
| TC_042_1 | Core | O | - | not started | not started |
| TC_026 | Core | M | - | not started | not started |
| TC_028 | Core | O | - | not started | not started |
| TC_030 | Core | M | `connector_unlock_failed` | story written | story written |
| TC_031 | Core | O | - | not started | not started |
| TC_032_1 | Core | M | - | not started | not started |
| TC_037_1 | Core | M | - | not started | not started |
| TC_037_3 | Core | M | - | not started | not started |
| TC_039 | Core | M | - | not started | not started |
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
| TC_088 | Core | M | - | not started | not started |
| TC_064 | Core | M | - | not started | not started |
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
| TC_051 | Core | M | `connector_cancelreservation_accepted` (partial) | story written | story written |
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

## Partial coverage

A partial story checks the CSMS side of one exchange, but not the whole
message sequence around it. Each line says what a full story must add, in
spec terms. The case stays "story written" until a story covers it fully.

| Story | Test cases | What a full story must add |
| --- | --- | --- |
| `transaction_remotestart_accepted` | TC_010, TC_011_1, TC_011_2 | After RemoteStartTransaction: Authorize, StatusNotification (Preparing), and either StartTransaction and StatusNotification (Charging), or StatusNotification (Available) after ConnectionTimeOut. TC_010 also needs the cable plugged in first |
| `transaction_remotestop_accepted` | TC_012 | A running transaction first; after RemoteStopTransaction: StopTransaction with reason Remote, then StatusNotification (Finishing, then Available) |
| `station_reset_hard_accepted` | TC_013 | After Reset: a new BootNotification and one StatusNotification (Available) per connector and for connector 0 |
| `station_reset_soft_accepted` | TC_014 | The same as for the hard reset |
| `configuration_get_accepted` | TC_019_1 | A GetConfiguration.req with no key, answered with every configuration key of the Core profile |
| `connector_cancelreservation_accepted` | TC_051 | A ReserveNow accepted first and StatusNotification (Reserved); after CancelReservation, StatusNotification (Available) |

`configuration_change_accepted` covers TC_021 fully when it runs with
key `MeterValueSampleInterval` and value `60`.

## Stories with no test case

These Octane stories cover no certification test case for a Central
System. They stay useful as building blocks or as spec checks.

| Story | Why no test case |
| --- | --- |
| `station_connection_established` | Building block: the WebSocket connection only |
| `station_boot_accepted` | Building block: `boot_sequence_accepted` covers the boot case |
| `connector_status_available` | Building block: one StatusNotification |
| `meter_values_periodic_accepted` | Sampled meter values are a Charge Point case only |
| `transaction_stop_accepted` | A local stop is a Charge Point case only |
| `connector_availability_operative` | ChangeAvailability has no case of its own for a Central System |
| `connector_availability_inoperative` | ChangeAvailability has no case of its own for a Central System |
| `connector_reservation_faulted` | Its case is not a certification case for a Central System |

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

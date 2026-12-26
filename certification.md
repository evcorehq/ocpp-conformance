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
| no endpoint | CitrineOS v2.1.0 has no OCPP 1.6 endpoint for the command, so the story is skipped and there is no baseline. The spec alone decides |
| not claimed | An optional or conditional case that the engine does not claim in its [PICS](pics-ocpp-1.6.md) |

For the engine, "passes" also means the result is equivalent to the
CitrineOS record: the same story result, the same message sequence, and
equal payloads once the free values are removed (message ids, timestamps,
transaction ids and intervals). Where CitrineOS has no passing record, the
story, written from the spec, decides alone.

The engine results come from run
[18f4795d636bb9d2](results/engine/README.md), compared with
`octane compare` against the CitrineOS run 18f4793b537596dd.

## Core

| Test case | Profile | Mandatory | Story | CitrineOS | Engine |
| --- | --- | --- | --- | --- | --- |
| TC_001 | Core | M | `boot_sequence_accepted` | passes | passes |
| TC_003 | Core | M | `transaction_pluginfirst_accepted` | passes | passes |
| TC_004_1 | Core | M | `transaction_identificationfirst_accepted` | passes | passes |
| TC_004_2 | Core | M | `transaction_identificationfirst_connection_timeout_available` | passes | passes |
| TC_005_1 | Core | M | `transaction_evside_disconnect_true_true` | passes | passes |
| TC_007 | Core | M | `transaction_cachedidtag_accepted` | passes | passes |
| TC_061 | Core | M | `cache_clear_accepted` | passes | passes |
| TC_010 | Core | M | `transaction_remotestart_pluginfirst_accepted` | passes | passes |
| TC_011_1 | Core | M | `transaction_remotestart_remotefirst_accepted` | passes | passes |
| TC_011_2 | Core | M | `transaction_remotestart_connection_timeout_available` | passes | passes |
| TC_012 | Core | M | `transaction_remotestop_accepted` | passes | passes |
| TC_013 | Core | M | `station_reset_hard_accepted` | passes | passes |
| TC_014 | Core | M | `station_reset_soft_accepted` | passes | passes |
| TC_017_1 | Core | M | `connector_unlock_accepted` | passes | passes |
| TC_017_2 | Core | M | `connector_unlock_notsupported` | passes | passes |
| TC_019_1 | Core | M | `configuration_get_accepted` | passes | passes |
| TC_019_2 | Core | M | `configuration_getkey_accepted` | passes | passes |
| TC_021 | Core | M | `configuration_change_accepted` | passes | passes |
| TC_023_1 | Core | M | `authorize_idtag_invalid` | passes | passes |
| TC_023_2 | Core | M | `authorize_idtag_expired` | passes | passes |
| TC_023_3 | Core | M | `authorize_idtag_blocked` | passes | passes |
| TC_024 | Core | M | `connector_lock_faulted` | passes | passes |
| TC_043_1 | Core | O | `locallist_full_notsupported` | passes | passes |
| TC_042_1 | Core | O | `locallist_version_notsupported` | passes | passes |
| TC_026 | Core | M | `transaction_remotestart_rejected` | passes | passes |
| TC_028 | Core | O | `transaction_remotestop_rejected` | passes | passes |
| TC_030 | Core | M | `connector_unlock_failed` | passes | passes |
| TC_031 | Core | O | `connector_unlock_unknown` | passes | passes |
| TC_032_1 | Core | M | `transaction_powerloss_stopped` | passes | passes |
| TC_037_1 | Core | M | `transaction_offlinestart_accepted` | passes | passes |
| TC_037_3 | Core | M | `transaction_offlinestart_deauthorized` | passes | passes |
| TC_039 | Core | M | `transaction_offline_accepted` | passes | passes |
| TC_040_1 | Core | O | `configuration_change_notsupported` | passes | passes |
| TC_040_2 | Core | O | `configuration_change_rejected` | passes | passes |
| TC_045_1 | Core | M | `diagnostics_upload_accepted` | passes | passes |
| TC_045_2 | Core | O | `diagnostics_upload_failed` | passes | passes |
| TC_054 | Core | M | `trigger_message_accepted` | passes | passes |
| TC_055 | Core | O | `trigger_message_rejected` | passes | passes |
| TC_073 | Core | M | `station_password_update_accepted` | discrepancy | passes |
| TC_075_1 | Core | M | `certificate_install_manufacturer_accepted` | no endpoint | passes |
| TC_075_2 | Core | M | `certificate_install_centralsystem_accepted` | no endpoint | passes |
| TC_076 | Core | M | `certificate_delete_accepted` | no endpoint | passes |
| TC_078 | Core | M | `certificate_install_rejected` | no endpoint | passes |
| TC_079 | Core | M | `log_security_upload_accepted` | no endpoint | passes |
| TC_080 | Core | M | `firmware_signed_update_accepted` | discrepancy | passes |
| TC_081 | Core | M | `firmware_signed_update_signature_invalid` | discrepancy | passes |
| TC_083 | Core | C | `station_securityprofile_upgrade_accepted` | discrepancy | passes |
| TC_085 | Core | M | `station_basicauth_accepted` | passes | passes |
| TC_086 | Core | M | `station_tls_accepted` | passes | passes |
| TC_088 | Core | M | `station_subprotocol_negotiated` | passes | passes |
| TC_064 | Core | M | `datatransfer_vendor_unknown` | discrepancy | passes |
| TC_042_2 | Core | M | `locallist_version_empty` | passes | passes |
| TC_043_3 | Core | M | `locallist_full_failed` | passes | passes |
| TC_043_4 | Core | M | `locallist_full_accepted` | passes | passes |
| TC_043_5 | Core | M | `locallist_differential_accepted` | passes | passes |
| TC_046 | Core | M | `transaction_reservation_accepted` | no endpoint | passes |
| TC_047 | Core | M | `connector_reservation_expired` | no endpoint | passes |
| TC_048_2 | Core | O | `connector_reservation_occupied` | no endpoint | passes |
| TC_048_3 | Core | O | `connector_reservation_unavailable` | no endpoint | passes |
| TC_048_4 | Core | M | `connector_reservation_rejected` | no endpoint | passes |
| TC_049 | Core | M | `station_reservation_accepted` | no endpoint | passes |
| TC_051 | Core | M | `connector_cancelreservation_accepted` | no endpoint | passes |
| TC_052 | Core | O | `connector_cancelreservation_rejected` | no endpoint | passes |
| TC_053 | Core | O | `transaction_reservation_parentidtag_accepted` | no endpoint | passes |

## Smart Charging

| Test case | Profile | Mandatory | Story | CitrineOS | Engine |
| --- | --- | --- | --- | --- | --- |
| TC_056 | Smart Charging | M | `chargingprofile_txdefault_accepted` | passes | passes |
| TC_057 | Smart Charging | M | `chargingprofile_tx_accepted` | passes | passes |
| TC_066 | Smart Charging | M | `chargingprofile_composite_accepted` | passes | passes |
| TC_067 | Smart Charging | M | `chargingprofile_clear_accepted` | passes | passes |
| TC_059 | Smart Charging | M | `transaction_remotestart_chargingprofile_accepted` | passes | passes |

## Advanced Security

| Test case | Profile | Mandatory | Story | CitrineOS | Engine |
| --- | --- | --- | --- | --- | --- |
| TC_074 | Advanced Security | M | `certificate_renew_accepted` | no endpoint | passes |
| TC_077 | Advanced Security | M | `certificate_renew_rejected` | no endpoint | passes |
| TC_087 | Advanced Security | M | `station_clientcertificate_accepted` | passes | passes |

## Notes on single cases

- The offline cases (TC_037_1, TC_037_3, TC_039) and the power-loss case
  (TC_032_1) stay in the wire tier. The story drops the WebSocket and
  reconnects, then sends the frames the station queued. OCPP 1.6 section
  3.7 says the Central System cannot tell a queued message from a new one,
  so no charger behaviour is needed.
- TC_046, TC_047, TC_048_2, TC_048_3, TC_048_4, TC_049, TC_051, TC_052 and
  TC_053: CitrineOS v2.1.0 has no OCPP 1.6 endpoint for ReserveNow and
  CancelReservation. The control adapter answers 501, and Octane skips the
  story.
- TC_075_1, TC_075_2, TC_076, TC_078 and TC_079: CitrineOS v2.1.0 has no
  OCPP 1.6 endpoint for InstallCertificate, DeleteCertificate and GetLog,
  so Octane skips the stories.
- TC_074 and TC_077: CitrineOS v2.1.0 has no OCPP 1.6 endpoint for
  ExtendedTriggerMessage, so Octane skips the stories.
- TC_073 ([D-006](discrepancies.md)), TC_080 and TC_081
  ([D-004](discrepancies.md)) and TC_083 ([D-007](discrepancies.md)):
  CitrineOS v2.1.0 breaks a requirement of the Security Whitepaper that the
  story checks.
- TC_086 and TC_087: CitrineOS v2.1.0 passes them in a full run. They fail when
  no earlier story reported the connector of the station
  ([D-025](discrepancies.md)).
- TC_083 is conditional: it applies to a Central System that supports more
  than one security profile. The engine does, so the case applies.
- TC_053: the story does not check the `parentIdTag` of Authorize.conf. The
  field is optional (section 7.8), and the reference CSMS does not store
  one.
- TC_064: section 4.3 says an unknown vendorId SHALL get `UnknownVendorId`,
  and the story checks that. CitrineOS v2.1.0 answers `Rejected`
  ([D-001](discrepancies.md)).
- Run `18f347c0edb58423`
  ([results/citrineos-v2.1.0/18f347c0edb58423/](results/citrineos-v2.1.0/18f347c0edb58423/))
  ran these 13 stories from the open Octane PRs: 12 passed and
  `datatransfer_vendor_unknown` failed. The CitrineOS column moves to
  "passes" only after a re-run at the merged Octane commit in
  `rig/octane.commit`.
- Run `18f35d6e808fbf66`
  ([results/citrineos-v2.1.0/18f35d6e808fbf66/](results/citrineos-v2.1.0/18f35d6e808fbf66/))
  ran the 36 stories of the engine run `18f35d75fc4cf83f` at the pinned
  Octane commit dcbc78b, with wire traces. 33 passed.
  `datatransfer_vendor_unknown` failed (D-001),
  `connector_reservation_faulted` failed (no operator step, see TC_051) and
  `connector_cancelreservation_accepted` was skipped. Every other story of
  the table passes against CitrineOS v2.1.0, and its CitrineOS cell says
  "passes".
- Run `18f4564aa0d18996`
  ([results/citrineos-v2.1.0/18f4564aa0d18996/](results/citrineos-v2.1.0/18f4564aa0d18996/))
  ran the 62 stories of the engine run `18f455dd03461d84` at Octane commit
  246626e: 47 passed, 5 failed (D-001 and four local list stories, which
  CitrineOS refused to send because of the values they used) and 10 were
  skipped (reservations).
- Run `18f45a6f991901e6`
  ([results/citrineos-v2.1.0/18f45a6f991901e6/](results/citrineos-v2.1.0/18f45a6f991901e6/))
  ran all 74 stories at Octane commit f92edfd, also with security profiles
  1 and 2: 53 passed, 6 failed (D-001 and D-004 to D-007) and 15 were
  skipped (no endpoint). The local list stories pass now.
- Run `18f4776554cd8280`
  ([results/citrineos-v2.1.0/18f4776554cd8280/](results/citrineos-v2.1.0/18f4776554cd8280/))
  ran all 79 stories at Octane commit 21b2004: the five Smart Charging
  stories pass, and the other 74 have the same status as in run
  `18f45a6f991901e6`.
- Run `18f4789e9f95be02`
  ([results/citrineos-v2.1.0/18f4789e9f95be02/](results/citrineos-v2.1.0/18f4789e9f95be02/))
  ran the same 79 stories and `station_clientcertificate_accepted` at Octane
  commit 0e36ef0: the new story fails (D-005), and the other 79 have the
  same status as in run `18f4776554cd8280`.
- Run `18f4793b537596dd`
  ([results/citrineos-v2.1.0/18f4793b537596dd/](results/citrineos-v2.1.0/18f4793b537596dd/))
  ran all 82 stories at Octane commit aea864d: the two renewal stories are
  skipped (no endpoint), and the other 80 have the same status as in run
  `18f4789e9f95be02`.
- TC_019_1: CitrineOS sends GetConfiguration with `"key": []`, the engine
  with no `key`. Both ask for every key: section 5.8 says that when the
  list is empty or missing, the Charge Point SHALL return a list of all
  configuration settings, and section 6.23 makes `key` 0..*. So the results
  count as equivalent.

## Partial coverage

A partial story checks the CSMS side of one exchange, but not every exchange
of the case. No row is partial now.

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
| `connector_reservation_faulted` | The source lists TC_048_1 for a Charge Point only |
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
8. Run `scripts/certificates.sh > certificates.json`. That file gives
   `octane score --certificates` the cases of each certificate and their
   stories. A script test fails when it does not follow the maps.

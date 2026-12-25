# Discrepancy log

This file records every place where a target under test and the OCPP spec
disagree. A target is CitrineOS (the behaviour baseline) or the engine.

## The rule

When CitrineOS and the spec disagree, the engine follows the spec. The
difference goes into this log, and the maintainer is told.

A discrepancy is **simple** by default. A simple discrepancy does not stop
the work.

A discrepancy is **complex** in three cases:

1. Following the spec could fail a certification test case that CitrineOS
   passes.
2. It changes an API or stored data.
3. The spec itself can be read in two ways.

A complex discrepancy waits for the maintainer's decision. Work on other cases goes
on meanwhile.

CitrineOS code is never changed to remove a discrepancy. A spec rule that
CitrineOS breaks cannot be a stable Octane story; the engine's Go tests
cover it instead.

## Columns

| Column | Meaning |
| --- | --- |
| Id | `D-` and a three-digit number, in order: `D-001`, `D-002` |
| Date | The date the entry was logged, as `YYYY-MM-DD` |
| Version | The OCPP version: 1.6, 2.0.1 or 2.1 |
| Spec reference | The spec document and section, with the requirement id if there is one |
| Target | CitrineOS (with its version) or the engine (with its commit) |
| What the spec says | The rule, in a short paraphrase |
| What the target does | The observed behaviour |
| Kind | simple or complex, by the rule above |
| Test case | The certification test case id, or `-` |
| Story | The Octane story id, or `-` |
| State | open, decided (with the decision and its date) or closed |

## Log

| Id | Date | Version | Spec reference | Target | What the spec says | What the target does | Kind | Test case | Story | State |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| D-001 | 2026-12-21 | 1.6 | OCPP 1.6 Edition 2, section 4.3 Data Transfer; section 7.23 DataTransferStatus | CitrineOS v2.1.0 | When the recipient has no implementation for the vendorId, it SHALL answer with status UnknownVendorId and no data | Answers a station's DataTransfer with an unknown vendorId with status Rejected | simple | TC_064 | `datatransfer_vendor_unknown` | open |
| D-002 | 2026-12-21 | 1.6 | OCPP-J 1.6, section 4.2.3 CallError, table of error codes | CitrineOS v2.1.0 | A payload with a field of the wrong type gets TypeConstraintViolation, a missing required field OccurenceConstraintViolation, an invalid field value PropertyConstraintViolation. FormationViolation is for a payload that is not syntactically correct or does not fit the PDU structure | Answers every schema fault in a 1.6 CALL with FormationViolation (checked with BootNotification: chargePointVendor as a number, chargePointVendor missing, chargePointVendor longer than 20 characters) | simple | - | - | open |
| D-003 | 2026-12-21 | 1.6 | OCPP-J 1.6, section 5.4 Reconnecting; OCPP 1.6 Security Whitepaper, section 2.3, A00.FR.207 | CitrineOS v2.1.0 | A station reconnects with the same identity, and the server matches it to the new connection. The spec has no rule that lets the server refuse a reconnect; HTTP 401 is for failed Basic authentication | Answers HTTP 401 to a station that reconnects at once after it closed its connection; the same reconnect 5 seconds later succeeds | simple | TC_013, TC_014 | `station_reset_hard_accepted`, `station_reset_soft_accepted` | open |
| D-004 | 2026-12-25 | 1.6 | OCPP 1.6 Security Whitepaper, L01 Secure Firmware Update; SignedUpdateFirmware.req | CitrineOS v2.1.0 | The Central System sends SignedUpdateFirmware.req with the location, the signing certificate and the signature | Has a REST endpoint for SignedUpdateFirmware, but always answers it with HTTP 500 "Invalid message format" and sends nothing: the action is missing from its table of 1.6 CALL schemas | simple | TC_080, TC_081 | `firmware_signed_update_accepted`, `firmware_signed_update_signature_invalid` | open |
| D-005 | 2026-12-25 | 1.6, 2.0.1, 2.1 | OCPP 1.6 Security Whitepaper, A00.FR.317 and A00.FR.421; OCPP 2.0.1 Part 2, A00.FR.318; OCPP 2.1 Part 2, A00.FR.318 | CitrineOS v2.1.0 | The Central System SHALL support four cipher suites: two need an ECDSA certificate and two an RSA certificate | Takes one certificate for each port, so with an RSA certificate the handshake with the two ECDSA suites fails | simple | TC_086, TC_087, TC_A_04 and TC_A_07 (2.0.1), TC_A_04, TC_A_06 and TC_A_07 (2.1) | `station_tls_accepted`, `station_clientcertificate_accepted`, `chargingstation_tls_accepted`, `chargingstation_clientcertificate_accepted` | open |
| D-006 | 2026-12-25 | 1.6 | OCPP 1.6 Security Whitepaper, A01.FR.03 | CitrineOS v2.1.0 | Once the station accepted the new AuthorizationKey, the Central System no longer accepts the old one | Refuses the new password with HTTP 401 and still accepts the old one | simple | TC_073 | `station_password_update_accepted` | open |
| D-007 | 2026-12-25 | 1.6, 2.0.1, 2.1 | OCPP 1.6 Security Whitepaper, A05.FR.09; OCPP 2.0.1 Part 2, A05.FR.07; OCPP 2.1 Part 2, A05.FR.07 | CitrineOS v2.1.0 | Once the station connected with the higher security profile, the Central System does not accept a lower one | Accepts a connection with security profile 1 after the station connected with profile 2 | simple | TC_083, TC_A_19 (2.0.1), TC_A_19 (2.1) | `station_securityprofile_upgrade_accepted`, `securityprofile_upgrade_accepted` | open |
| D-008 | 2026-12-25 | 1.6 | OCPP 1.6 Security Whitepaper, A00.FR.404 | CitrineOS v2.1.0 | With security profile 3 the Central System checks that the organizationName of the client certificate is the CPO of the station | Compares the commonName with the serial number only (read in the code of the published image; no story checks it) | simple | - | - | open |
| D-009 | 2026-12-25 | 2.0.1, 2.1 | OCPP 2.0.1 Part 2, B02 Cold Boot Charging Station - Pending; Part 6, TC_B_31_CSMS | CitrineOS v2.1.0 | The next request that a pending station gets is the TriggerMessageRequest of the operator. The spec allows a CSMS to ask for a report in this state too | Sends a GetBaseReportRequest by itself to a station that it answers with Pending, before the request of the operator | simple | TC_B_31 (2.0.1), TC_B_31 (2.1) | `chargingstation_boot_triggered` | open |
| D-010 | 2026-12-25 | 2.0.1, 2.1 | OCPP 2.0.1 Part 2, O01 Set DisplayMessage and O04 Get Specific DisplayMessages | CitrineOS v2.1.0 | The CSO asks for the messages of a station, and then the CSMS sends a GetDisplayMessagesRequest. No rule forbids another one | Sends a GetDisplayMessagesRequest by itself after the station accepted a SetDisplayMessageRequest. It can come before the request of the operator, also after the station connected again | simple | TC_O_07, TC_O_13 (2.0.1), TC_O_01, TC_O_07, TC_O_14 and TC_O_26 (2.1) | `displaymessage_get_id`, `displaymessage_starttime_accepted`, `displaymessage_endtime_accepted`, `displaymessage_set_accepted`, `displaymessage_set_rejected` | open |
| D-011 | 2026-12-25 | 2.0.1, 2.1 | OCPP 2.0.1 Part 2, N06.FR.04 | CitrineOS v2.1.0 | The CSMS SHALL NOT put more ids in a ClearVariableMonitoringRequest than the station allows in ItemsPerMessageClearVariableMonitoring | Sends two ids in one request to a station that answered 1 | simple | TC_N_18 (2.0.1), TC_N_18 (2.1) | `variablemonitor_clear_split` | open |
| D-012 | 2026-12-25 | 2.0.1, 2.1 | OCPP 2.0.1 Part 2, O03 Get All DisplayMessages, scenario step 5 | CitrineOS v2.1.0 | The CSMS answers a NotifyDisplayMessagesRequest that carries the requestId of its GetDisplayMessagesRequest with a NotifyDisplayMessagesResponse | Sometimes answers with a CALLERROR PropertyConstraintViolation, "RequestId was not provided in a GetDisplayMessagesRequest", although it sent that requestId just before. The story passed in run 51823200459 and failed in run 51829097678. The cause is not known | simple | TC_O_02 (2.0.1), TC_O_02 (2.1) | `displaymessage_get_all` | open |
| D-013 | 2026-12-25 | 2.1 | OCPP 2.1 Part 2, section 3.73 OCPPVersionEnumType; B09 Setting a new NetworkConnectionProfile | CitrineOS v2.1.0 | The field ocppVersion of a NetworkConnectionProfile can be OCPP21 | Its REST endpoint of OCPP 2.1 for SetNetworkProfile answers HTTP 400 to OCPP21: "must be equal to one of the allowed values" | simple | TC_B_100 (2.1) | `networkprofile_set_credentials` | open |

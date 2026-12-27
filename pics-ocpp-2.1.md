# Draft PICS: OCPP 2.1, all profiles

This is the draft Protocol Implementation Conformance Statement (PICS) of
the engine for the six certification profiles of OCPP 2.1. It follows OCPP 2.1
Part 5 (Certification Profiles), section 3.2 "Optional feature list for CSMS",
and its additional questions for a CSMS, in
[aasanchez/ocpp.md](https://github.com/aasanchez/ocpp.md).

The DUT is the engine with the
[reference CSMS](https://github.com/evcorehq/reference-csms), because the
engine asks a CSMS for each business answer. No test laboratory has run it:
the evidence is our own runs `18f4df955892acdf`, `18f4df9d2b43d489`,
`18f4df96d3abfade`, `18f4df9538f766d0`, `18f4e0364128ebd0` and
`18f4df9706e5c1af`, in
[certification-ocpp-2.1.md](certification-ocpp-2.1.md).

## General information

| Item | Value |
| --- | --- |
| Vendor name | To be decided |
| DUT | CSMS |
| OCPP Software version | Core 6602f3e, gateway 3096965, reference CSMS 03f3780. No release yet |
| Communication technology | Ethernet |

## Claimed profiles

| Profile | Claimed | Why |
| --- | --- | --- |
| Core | Yes | All 114 mandatory cases pass, and the 119 conditional cases too |
| Advanced Security | Yes | All 5 mandatory cases pass |
| Smart Charging | Yes | All 27 mandatory and 10 conditional cases pass |
| ISO 15118 Support | Yes | All 44 mandatory cases pass, and the conditional case too |
| Bidirectional Power Transfer | Yes | All 5 mandatory and 6 conditional cases pass |
| DER Control | Yes | Both mandatory cases pass |

## Optional features

The ids come from the source. For a CSMS, "Yes" means that the engine sends
or answers the messages of the feature.

| Id | Feature | Supported | Evidence |
| --- | --- | --- | --- |
| C-11 | Unlock connector | Yes | TC_F_06 |
| C-13 | Reset per EVSE | Yes | TC_B_25 to TC_B_27 |
| C-14 | Customer information by customer identifier | Yes | TC_N_62 |
| C-15 | Scheduled firmware updates | Yes | TC_L_02, TC_L_03 |
| C-16 | Transaction status | Yes | TC_E_29 to TC_E_31, TC_E_33, TC_E_34 |
| C-17 | Configuration inventory | Yes | TC_B_12 |
| C-29.1 | Trigger MeterValues | Yes | TC_F_11, TC_F_12 |
| C-29.2 | Trigger TransactionEvent | Yes | TC_F_13, TC_F_14 |
| C-29.3 | Trigger LogStatusNotification | Yes | TC_F_15 |
| C-29.4 | Trigger FirmwareStatusNotification | Yes | TC_F_18 |
| C-29.5 | Trigger StatusNotification | Yes | TC_F_23, TC_F_24 |
| C-29.7 | Trigger CustomTrigger | Yes | TC_F_100 |
| C-30, C-36 | RFID ISO14443, local and remote start | Yes | The stories use this type |
| C-31, C-37 | RFID ISO15693, local and remote start | Yes | The engine passes every type to its CSMS. No story uses this one |
| C-32 to C-34 | KeyCode, locally generated id, MacAddress | Yes | The same |
| C-35, C-39 | NoAuthorization, local and remote start | Yes | The same |
| C-38 | Centrally generated id | Yes | The same |
| C-44 | BootNotification Pending before Accepted | Yes | TC_B_02, TC_B_30, TC_B_31 |
| C-45 | More than one element in GetVariablesRequest | Yes | TC_B_07 |
| C-46 | More than one element in SetVariablesRequest | Yes | TC_B_10 |
| C-50.1 | Full inventory during onboarding | No | The engine sends no request that its CSMS did not ask for |
| C-50.2 | Full inventory, manual trigger | Yes | TC_B_13 |
| C-61 | Security profile 1 | Yes | TC_A_01 to TC_A_03, TC_A_19 |
| C-65 | DataCollectorLog | Yes | TC_N_100 |
| C-76 | Battery swapping stations | Yes | TC_S_102, TC_S_103 |
| R-0 | Reservation | Yes | TC_H_01, TC_H_07, TC_H_17, TC_H_19, TC_H_20, TC_H_22 |
| R-1 | Reservation of a connector type | Yes | TC_H_15 |
| R-2 | Reservation of an unspecified EVSE | Yes | TC_H_08, TC_H_14 |
| LA-0 | Local Authorization List | Yes | TC_D_01 to TC_D_04, TC_D_09 |
| LA-2 | GetLocalListVersion | Yes | TC_D_08 |
| DM-0 | Advanced Device Management | Yes | The TC_N cases, TC_B_18 |
| UI-0 | Advanced User Interface | Yes | The TC_O cases, TC_I_01, TC_I_02 |
| P-0 | Payment | Yes | TC_E_102, TC_E_109 to TC_E_111, the TC_C and TC_I cases from 101 on |
| SC-3 | Limit based on the state of charge | Yes | TC_K_102 |
| SC-4 | TxDefaultProfile on EVSE 0 | Yes | TC_K_10 |
| SC-6 | Priority charging | Yes | TC_K_104, TC_K_118 |
| SC-7 | Randomized delay | Yes | TC_K_106 |
| SC-10 | Control by an energy management system | Yes | TC_K_48, TC_K_50 to TC_K_52, TC_K_109 |
| ISO-4 | Customer information by certificate | Yes | TC_N_63 |
| BPT-1 | Frequency support | Yes | TC_Q_117, TC_Q_120, TC_Q_121 |

## Cipher suites

A CSMS must support four cipher suites (Part 2, A00.FR.318). TC_A_04 checks
each one with security profile 2.

| Cipher suite | Supported |
| --- | --- |
| TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256 | Yes |
| TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384 | Yes |
| TLS_RSA_WITH_AES_128_GCM_SHA256 | Yes |
| TLS_RSA_WITH_AES_256_GCM_SHA384 | Yes |

The gateway needs an RSA and an ECDSA certificate for them.

## Additional questions for a CSMS

| Id | Question | Answer |
| --- | --- | --- |
| AQ-12 | Is a full inventory asked for while a station boots? | No |
| AQ-13, AQ-14 | Absolute and recurring charging profiles? | Yes, for TxDefaultProfile and ChargingStationMaxProfile. The engine sends the profile that its CSMS gives |
| AQ-16 | Does the CSMS refuse unknown stations when they connect? | Yes, with HTTP 404 |
| AQ-17 | Can the CSMS first answer Pending or Rejected to a BootNotificationRequest? | Yes. The operator of the CSMS chooses the answer for each station |

## Performance measurement

Part 5 asks for the measured value of each parameter, with no limit. None is
measured yet.

## Open before a certification

- A release of each program, and the vendor name.
- The performance values.
- A certificate for the gateway that the test laboratory trusts.
- A Certificate Authority for the certificates of the stations. The one of
  the reference CSMS is for tests only.

## Outside the test cases

No station of another vendor has sent a SEND message to the engine. Octane
proves it: EVerest 2026.10.0 does not implement periodic event streams.

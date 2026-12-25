# Draft PICS: OCPP 1.6, full certificate

This is the draft Protocol Implementation Conformance Statement (PICS) of
the engine for the full OCPP 1.6 certificate: Core, Smart Charging and
Advanced Security. It follows Appendix A of
[OCPP 1.6 Test Procedure & Test Plans](https://github.com/aasanchez/ocpp.md/blob/main/certification/test-plans-ocpp-16.md#appendix-a-protocol-implementation-conformance-statement)
(v2.4.1).

The DUT is the engine with the
[reference CSMS](https://github.com/evcorehq/reference-csms), because the
engine asks a CSMS for each business answer. No test laboratory has run it:
the evidence is our own run 18f4795d636bb9d2,
[certification.md](certification.md).

## General information

| Item | Value |
| --- | --- |
| Vendor name | To be decided |
| DUT | CSMS |
| Product subtype | N.A. |
| OCPP Software version | Core 97603cc, gateway b20f22d, reference CSMS fa9c484. No release yet |
| Support for milliseconds in OCPP messages | Yes |
| Communication technology | Ethernet |

The rows for a Charging Station only (type, sockets, cable, RFID readers) do
not apply.

## Claimed profiles

| Profile | Claimed | Why |
| --- | --- | --- |
| Core | Yes | All 51 mandatory cases pass |
| Smart Charging | Yes | All 5 mandatory cases pass |
| Advanced Security | Yes | All 3 mandatory cases pass |

## Optional features

The ids come from the source. For a CSMS, "Yes" means that the engine sends
or answers the messages of the feature.

| Id | Feature | Supported | Evidence |
| --- | --- | --- | --- |
| C-04 | Authorization Cache | Yes | TC_007, TC_061 |
| C-11 | Security Profile 1 | Yes | TC_085 |
| R-0 | Reservations | Yes | TC_046 to TC_053 |
| R-1 | Reservations of the entire Charging Station | Yes | TC_049 |
| LA-0 | Local Authorization List Management | Yes | TC_042_2, TC_043_3 to TC_043_5 |
| RT-0 | Remote Trigger | Yes | TC_054, TC_055 |
| SC-1 | Charging rate units | Both (A and W) | The engine sends the unit that its CSMS gives. TC_056, TC_057, TC_059, TC_066 and TC_067 ran with A; no story uses W |

C-02, C-03, C-05, C-06, C-07, C-08 and C-10 are the configuration of a
Charging Station. A CSMS sets their keys with ChangeConfiguration.req.

## Optional and conditional cases

The engine claims all 13, because each one passes.

| Test case | Requirement | Claimed |
| --- | --- | --- |
| TC_028 | O | Yes |
| TC_031 | O | Yes |
| TC_040_1 | O | Yes |
| TC_040_2 | O | Yes |
| TC_042_1 | O | Yes |
| TC_043_1 | O | Yes |
| TC_045_2 | O | Yes |
| TC_048_2 | O | Yes |
| TC_048_3 | O | Yes |
| TC_052 | O | Yes |
| TC_053 | O | Yes |
| TC_055 | O | Yes |
| TC_083 | C: the DUT supports more than one security profile | Yes |

## Cipher suites

A CSMS must support four cipher suites (Security Whitepaper, A00.FR.317 and
A00.FR.421). TC_086 checks each one with security profile 2, and TC_087 with
security profile 3.

| Cipher suite | Supported |
| --- | --- |
| TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256 | Yes |
| TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384 | Yes |
| TLS_RSA_WITH_AES_128_GCM_SHA256 | Yes |
| TLS_RSA_WITH_AES_256_GCM_SHA384 | Yes |

The gateway needs an RSA and an ECDSA certificate for them.

## Additional question for a CSMS

| Id | Question | Answer |
| --- | --- | --- |
| AQ-10 | Can the CSMS first respond to a BootNotification with status Pending or Rejected? | No with the reference CSMS, which always answers Accepted. The engine can: it sends the answer that its CSMS gives |

## Limits

| Limit | Value |
| --- | --- |
| Supported file transfer protocols | Not a limit of the engine: it passes the URL to the station and transfers no file |

The other limits of the source belong to a Charging Station.

## Performance measurement

| Name | Value |
| --- | --- |
| OCPP response timeout | To be measured |
| Response time Authorize | To be measured |

## Open before a certification

- A release of each program, and the vendor name.
- The performance values.
- A certificate for the gateway that the test laboratory trusts.
- A Certificate Authority for the certificates of the stations. The one of
  the reference CSMS is for tests only.

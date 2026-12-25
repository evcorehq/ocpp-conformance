# Certification map: OCPP 2.0.1

This file maps each OCPP 2.0.1 certification test case for a CSMS to the
Octane stories that cover it, and records its result against CitrineOS and
against the engine. [certification.md](certification.md) does the same for
OCPP 1.6, and explains the status values.

It lists test case ids only. It copies no test case title and no test case
text: the test case documents belong to the Open Charge Alliance.

## Source

The ids, profiles and requirement levels come from the column "Conf. test for
CSMS" of OCPP 2.0.1 Part 5, section 4, in
[aasanchez/ocpp.md](https://github.com/aasanchez/ocpp.md).

## Summary

| Profile | M | C | Total |
| --- | --- | --- | --- |
| Core | 104 | 83 | 187 |
| Advanced Security | 4 | 0 | 4 |
| All | 108 | 83 | 191 |

The engine covers every conditional case. Three groups are not in this map
yet: Smart Charging, ISO 15118, and the cases that only a CSMS with ISO 15118
certificates has.

The engine results come from run `18f48c60ca19c427`.
The CitrineOS results come from run `none`.
A case passes when all its stories pass.

## Core

| Test case | Profile | Mandatory | Story | CitrineOS | Engine |
| --- | --- | --- | --- | --- | --- |
| TC_A_01 | Core | M | `chargingstation_basicauth_accepted` | story written | passes |
| TC_A_02 | Core | M | `chargingstation_basicauth_accepted` | story written | passes |
| TC_A_03 | Core | M | `chargingstation_basicauth_accepted` | story written | passes |
| TC_A_04 | Core | M | `chargingstation_tls_accepted` | story written | passes |
| TC_A_06 | Core | M | `chargingstation_tls_accepted` | story written | passes |
| TC_A_09 | Core | M | - | not started | not started |
| TC_A_10 | Core | M | - | not started | not started |
| TC_A_19 | Core | C | - | not started | not started |
| TC_B_01 | Core | M | `chargingstation_boot_accepted` | story written | passes |
| TC_B_02 | Core | C | `chargingstation_boot_pending` | story written | passes |
| TC_B_06 | Core | M | - | not started | not started |
| TC_B_07 | Core | C | - | not started | not started |
| TC_B_09 | Core | M | - | not started | not started |
| TC_B_10 | Core | C | - | not started | not started |
| TC_B_12 | Core | C | - | not started | not started |
| TC_B_13 | Core | C | - | not started | not started |
| TC_B_18 | Core | C | - | not started | not started |
| TC_B_20 | Core | M | - | not started | not started |
| TC_B_21 | Core | M | - | not started | not started |
| TC_B_22 | Core | M | - | not started | not started |
| TC_B_25 | Core | C | - | not started | not started |
| TC_B_26 | Core | C | - | not started | not started |
| TC_B_27 | Core | C | - | not started | not started |
| TC_B_30 | Core | C | `chargingstation_boot_messages_refused` | story written | passes |
| TC_B_31 | Core | C | `chargingstation_boot_triggered` | story written | passes |
| TC_B_42 | Core | M | - | not started | not started |
| TC_B_44 | Core | M | - | not started | not started |
| TC_B_58 | Core | M | `chargingstation_subprotocol_negotiated` | story written | passes |
| TC_C_02 | Core | M | - | not started | not started |
| TC_C_06 | Core | M | - | not started | not started |
| TC_C_07 | Core | M | - | not started | not started |
| TC_C_08 | Core | M | - | not started | not started |
| TC_C_20 | Core | M | - | not started | not started |
| TC_C_37 | Core | M | - | not started | not started |
| TC_C_38 | Core | M | - | not started | not started |
| TC_C_39 | Core | M | - | not started | not started |
| TC_C_40 | Core | C | - | not started | not started |
| TC_C_43 | Core | C | - | not started | not started |
| TC_C_47 | Core | M | - | not started | not started |
| TC_C_48 | Core | M | - | not started | not started |
| TC_C_49 | Core | M | - | not started | not started |
| TC_D_01 | Core | C | - | not started | not started |
| TC_D_02 | Core | C | - | not started | not started |
| TC_D_03 | Core | C | - | not started | not started |
| TC_D_04 | Core | C | - | not started | not started |
| TC_D_08 | Core | C | - | not started | not started |
| TC_D_09 | Core | C | - | not started | not started |
| TC_E_01 | Core | M | - | not started | not started |
| TC_E_02 | Core | M | - | not started | not started |
| TC_E_03 | Core | M | - | not started | not started |
| TC_E_04 | Core | M | - | not started | not started |
| TC_E_07 | Core | M | - | not started | not started |
| TC_E_08 | Core | M | - | not started | not started |
| TC_E_09 | Core | M | - | not started | not started |
| TC_E_10 | Core | M | - | not started | not started |
| TC_E_11 | Core | M | - | not started | not started |
| TC_E_12 | Core | M | - | not started | not started |
| TC_E_14 | Core | M | - | not started | not started |
| TC_E_15 | Core | M | - | not started | not started |
| TC_E_16 | Core | M | - | not started | not started |
| TC_E_17 | Core | M | - | not started | not started |
| TC_E_19 | Core | M | - | not started | not started |
| TC_E_20 | Core | M | - | not started | not started |
| TC_E_21 | Core | M | - | not started | not started |
| TC_E_22 | Core | M | - | not started | not started |
| TC_E_26 | Core | M | - | not started | not started |
| TC_E_29 | Core | C | - | not started | not started |
| TC_E_30 | Core | C | - | not started | not started |
| TC_E_31 | Core | C | - | not started | not started |
| TC_E_33 | Core | C | - | not started | not started |
| TC_E_34 | Core | C | - | not started | not started |
| TC_E_38 | Core | M | - | not started | not started |
| TC_E_39 | Core | M | - | not started | not started |
| TC_E_53 | Core | M | - | not started | not started |
| TC_F_01 | Core | M | - | not started | not started |
| TC_F_02 | Core | M | - | not started | not started |
| TC_F_03 | Core | M | - | not started | not started |
| TC_F_04 | Core | M | - | not started | not started |
| TC_F_06 | Core | C | - | not started | not started |
| TC_F_11 | Core | C | - | not started | not started |
| TC_F_12 | Core | C | - | not started | not started |
| TC_F_13 | Core | C | - | not started | not started |
| TC_F_14 | Core | C | - | not started | not started |
| TC_F_15 | Core | C | - | not started | not started |
| TC_F_18 | Core | C | - | not started | not started |
| TC_F_20 | Core | M | - | not started | not started |
| TC_F_23 | Core | C | - | not started | not started |
| TC_F_24 | Core | C | - | not started | not started |
| TC_F_27 | Core | M | - | not started | not started |
| TC_G_03 | Core | M | - | not started | not started |
| TC_G_04 | Core | M | - | not started | not started |
| TC_G_05 | Core | M | - | not started | not started |
| TC_G_06 | Core | M | - | not started | not started |
| TC_G_07 | Core | M | - | not started | not started |
| TC_G_08 | Core | M | - | not started | not started |
| TC_G_11 | Core | M | - | not started | not started |
| TC_G_14 | Core | M | - | not started | not started |
| TC_G_17 | Core | M | - | not started | not started |
| TC_G_20 | Core | M | - | not started | not started |
| TC_H_01 | Core | C | - | not started | not started |
| TC_H_07 | Core | C | - | not started | not started |
| TC_H_08 | Core | C | - | not started | not started |
| TC_H_14 | Core | C | - | not started | not started |
| TC_H_15 | Core | C | - | not started | not started |
| TC_H_17 | Core | C | - | not started | not started |
| TC_H_19 | Core | C | - | not started | not started |
| TC_H_20 | Core | C | - | not started | not started |
| TC_H_22 | Core | C | - | not started | not started |
| TC_I_01 | Core | C | - | not started | not started |
| TC_I_02 | Core | C | - | not started | not started |
| TC_J_01 | Core | M | - | not started | not started |
| TC_J_02 | Core | M | - | not started | not started |
| TC_J_03 | Core | M | - | not started | not started |
| TC_J_04 | Core | M | - | not started | not started |
| TC_J_07 | Core | M | - | not started | not started |
| TC_J_08 | Core | M | - | not started | not started |
| TC_J_09 | Core | M | - | not started | not started |
| TC_J_10 | Core | M | - | not started | not started |
| TC_J_11 | Core | M | - | not started | not started |
| TC_L_01 | Core | M | - | not started | not started |
| TC_L_02 | Core | C | - | not started | not started |
| TC_L_03 | Core | C | - | not started | not started |
| TC_L_04 | Core | M | - | not started | not started |
| TC_L_05 | Core | M | - | not started | not started |
| TC_L_06 | Core | M | - | not started | not started |
| TC_L_07 | Core | M | - | not started | not started |
| TC_L_08 | Core | M | - | not started | not started |
| TC_L_09 | Core | M | - | not started | not started |
| TC_L_10 | Core | M | - | not started | not started |
| TC_L_11 | Core | M | - | not started | not started |
| TC_L_13 | Core | M | - | not started | not started |
| TC_M_01 | Core | M | - | not started | not started |
| TC_M_02 | Core | M | - | not started | not started |
| TC_M_05 | Core | M | - | not started | not started |
| TC_M_13 | Core | M | - | not started | not started |
| TC_M_18 | Core | M | - | not started | not started |
| TC_M_19 | Core | M | - | not started | not started |
| TC_M_20 | Core | M | - | not started | not started |
| TC_M_21 | Core | M | - | not started | not started |
| TC_N_01 | Core | C | - | not started | not started |
| TC_N_02 | Core | C | - | not started | not started |
| TC_N_03 | Core | C | - | not started | not started |
| TC_N_05 | Core | C | - | not started | not started |
| TC_N_08 | Core | C | - | not started | not started |
| TC_N_16 | Core | C | - | not started | not started |
| TC_N_17 | Core | C | - | not started | not started |
| TC_N_18 | Core | C | - | not started | not started |
| TC_N_21 | Core | C | - | not started | not started |
| TC_N_24 | Core | C | - | not started | not started |
| TC_N_25 | Core | M | - | not started | not started |
| TC_N_27 | Core | M | - | not started | not started |
| TC_N_28 | Core | M | - | not started | not started |
| TC_N_29 | Core | M | - | not started | not started |
| TC_N_30 | Core | M | - | not started | not started |
| TC_N_31 | Core | M | - | not started | not started |
| TC_N_32 | Core | M | - | not started | not started |
| TC_N_34 | Core | M | - | not started | not started |
| TC_N_35 | Core | M | - | not started | not started |
| TC_N_36 | Core | M | - | not started | not started |
| TC_N_44 | Core | C | - | not started | not started |
| TC_N_46 | Core | C | - | not started | not started |
| TC_N_47 | Core | C | - | not started | not started |
| TC_N_49 | Core | C | - | not started | not started |
| TC_N_50 | Core | C | - | not started | not started |
| TC_N_60 | Core | C | - | not started | not started |
| TC_N_62 | Core | C | - | not started | not started |
| TC_O_01 | Core | C | - | not started | not started |
| TC_O_02 | Core | C | - | not started | not started |
| TC_O_03 | Core | C | - | not started | not started |
| TC_O_04 | Core | C | - | not started | not started |
| TC_O_05 | Core | C | - | not started | not started |
| TC_O_06 | Core | C | - | not started | not started |
| TC_O_07 | Core | C | - | not started | not started |
| TC_O_08 | Core | C | - | not started | not started |
| TC_O_09 | Core | C | - | not started | not started |
| TC_O_10 | Core | C | - | not started | not started |
| TC_O_12 | Core | C | - | not started | not started |
| TC_O_13 | Core | C | - | not started | not started |
| TC_O_14 | Core | C | - | not started | not started |
| TC_O_17 | Core | C | - | not started | not started |
| TC_O_18 | Core | C | - | not started | not started |
| TC_O_19 | Core | C | - | not started | not started |
| TC_O_26 | Core | C | - | not started | not started |
| TC_O_27 | Core | C | - | not started | not started |
| TC_O_28 | Core | C | - | not started | not started |
| TC_P_02 | Core | M | - | not started | not started |
| TC_P_03 | Core | M | - | not started | not started |

## Advanced Security

| Test case | Profile | Mandatory | Story | CitrineOS | Engine |
| --- | --- | --- | --- | --- | --- |
| TC_A_07 | Advanced Security | M | - | not started | not started |
| TC_A_08 | Advanced Security | M | - | not started | not started |
| TC_A_11 | Advanced Security | M | - | not started | not started |
| TC_A_14 | Advanced Security | M | - | not started | not started |

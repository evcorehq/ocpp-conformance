# Certification map: OCPP 2.1

This file maps each OCPP 2.1 certification test case for a CSMS to the Octane
stories that cover it, and records its result against CitrineOS and against
the engine. [certification.md](certification.md) does the same for OCPP 1.6,
and explains the status values.
[certification-ocpp-2.0.1.md](certification-ocpp-2.0.1.md) has OCPP 2.0.1.

It lists test case ids only. It copies no test case title and no test case
text: the test case documents belong to the Open Charge Alliance.

## Source

The ids, profiles and requirement levels come from the column "Conf. test for
CSMS" of OCPP 2.1 Part 5, section 4, in
[aasanchez/ocpp.md](https://github.com/aasanchez/ocpp.md), with items 5.3, 5.4
and 5.6 of the errata of September 2026.

A story whose id ends in `@2.1` is one that runs in OCPP 2.0.1 and in OCPP
2.1: this is its run in OCPP 2.1.

## Summary

| Profile | M | C | Total |
| --- | --- | --- | --- |
| Core | 114 | 119 | 233 |
| Advanced Security | 5 | 0 | 5 |
| Smart Charging | 27 | 10 | 37 |
| ISO 15118 Support | 44 | 1 | 45 |
| Bidirectional Power Transfer | 5 | 6 | 11 |
| DER Control | 2 | 0 | 2 |
| All | 178 | 136 | 314 |

A case that two profiles need counts once in the last row. TC_K_10 is conditional
for Smart Charging and mandatory for ISO 15118 Support.

The engine results come from runs `18f5346c02ac934a`,
`18f536f4a51f2a82`, `18f536fbf34a654d`, `18f5346e929cba10`,
`18f536fa70ef7729` and `18f536fd002c1a7d`.
The CitrineOS results come from runs `18f53715550310b7`,
`18f53710a2505a85`, `18f53716f5d81a61`, `18f53446773d63d0`,
`18f5356c04751f34` and `18f53568a98d2903`.
A case passes when all its stories pass in all these runs.

## Core

| Test case | Mandatory | Story | CitrineOS | Engine |
| --- | --- | --- | --- | --- |
| TC_A_01 | M | `chargingstation_basicauth_accepted@2.1` | passes | passes |
| TC_A_02 | M | `chargingstation_basicauth_accepted@2.1` | passes | passes |
| TC_A_03 | M | `chargingstation_basicauth_accepted@2.1` | passes | passes |
| TC_A_04 | M | `chargingstation_tls_accepted@2.1` | passes | passes |
| TC_A_06 | M | `chargingstation_tls_version_refused@2.1` | passes | passes |
| TC_A_09 | M | `basicauthpassword_update_accepted@2.1` | passes | passes |
| TC_A_10 | M | `basicauthpassword_update_rejected@2.1` | passes | passes |
| TC_A_19 | C | `securityprofile_upgrade_accepted@2.1` | discrepancy | passes |
| TC_B_01 | M | `chargingstation_boot_accepted@2.1` | passes | passes |
| TC_B_02 | C | `chargingstation_boot_pending@2.1` | passes | passes |
| TC_B_06 | M | `variables_get_single_accepted@2.1` | passes | passes |
| TC_B_07 | C | `variables_get_multiple_accepted@2.1` | passes | passes |
| TC_B_09 | M | `variables_set_single_accepted@2.1` | passes | passes |
| TC_B_10 | C | `variables_set_multiple_accepted@2.1` | passes | passes |
| TC_B_12 | C | `basereport_configuration_accepted@2.1` | passes | passes |
| TC_B_13 | C | `basereport_full_accepted@2.1` | passes | passes |
| TC_B_18 | C | `customreport_component_accepted@2.1` | passes | passes |
| TC_B_20 | M | `chargingstation_reset_onidle_accepted@2.1` | passes | passes |
| TC_B_21 | M | `chargingstation_reset_onidle_scheduled@2.1` | passes | passes |
| TC_B_22 | M | `chargingstation_reset_immediate_accepted@2.1` | passes | passes |
| TC_B_25 | C | `evse_reset_onidle_accepted@2.1` | passes | passes |
| TC_B_26 | C | `evse_reset_onidle_scheduled@2.1` | passes | passes |
| TC_B_27 | C | `evse_reset_immediate_accepted@2.1` | passes | passes |
| TC_B_30 | C | `chargingstation_boot_messages_refused@2.1` | passes | passes |
| TC_B_31 | C | `chargingstation_boot_triggered@2.1` | passes | passes |
| TC_B_42 | M | `networkprofile_set_accepted@2.1` | passes | passes |
| TC_B_44 | M | `networkprofile_set_failed@2.1` | passes | passes |
| TC_B_58 | M | `chargingstation_subprotocol_negotiated_ocpp21` | passes | passes |
| TC_B_100 | M | `networkprofile_set_credentials` | discrepancy | passes |
| TC_B_103 | M | `chargingstation_reset_resume_transaction` | discrepancy | passes |
| TC_B_104 | M | `chargingstation_reset_resume_idle` | discrepancy | passes |
| TC_B_105 | M | `networkconfiguration_set_accepted` | passes | passes |
| TC_C_02 | M | `idtoken_unknown_refused@2.1` | passes | passes |
| TC_C_06 | M | `idtoken_blocked_refused@2.1` | passes | passes |
| TC_C_07 | M | `idtoken_expired_refused@2.1` | passes | passes |
| TC_C_08 | M | `transaction_cachedtoken_accepted@2.1` | passes | passes |
| TC_C_20 | M | `transaction_cachedtoken_refused@2.1` | passes | passes |
| TC_C_37 | M | `authorizationcache_clear_accepted@2.1` | passes | passes |
| TC_C_38 | M | `authorizationcache_clear_rejected@2.1` | passes | passes |
| TC_C_39 | M | `idtoken_group_accepted@2.1` | passes | passes |
| TC_C_40 | C | `localauthlist_group_accepted@2.1` | passes | passes |
| TC_C_43 | C | `localauthlist_group_confirmed@2.1` | passes | passes |
| TC_C_47 | M | `masterpass_stop_all_accepted@2.1` | passes | passes |
| TC_C_48 | M | `masterpass_stop_one_accepted@2.1` | passes | passes |
| TC_C_49 | M | `masterpass_stop_all_accepted@2.1` | passes | passes |
| TC_C_103 | C | `prepaid_balance_accepted` | no endpoint | passes |
| TC_C_104 | C | `prepaid_nocredit_refused` | no endpoint | passes |
| TC_C_108 | C | `payment_vatnumber_validated` | passes | passes |
| TC_C_113 | C | `payment_terminal_canceled` | discrepancy | passes |
| TC_C_117 | C | `payment_settled_bycsms` | discrepancy | passes |
| TC_C_118 | C | `payment_receipt_bycsms` | discrepancy | passes |
| TC_C_119 | C | `payment_settlement_failed` | discrepancy | passes |
| TC_C_120 | C | `payment_settlement_rejected` | discrepancy | passes |
| TC_C_125 | C | `payment_kiosk_centralcost` | no endpoint | passes |
| TC_C_126 | C | `payment_kiosk_localcost` | no endpoint | passes |
| TC_C_131 | C | `payment_qrcode_accepted` | no endpoint | passes |
| TC_C_132 | C | `payment_qrcode_incomplete` | no endpoint | passes |
| TC_C_133 | C | `payment_qrcode_expired` | no endpoint | passes |
| TC_D_01 | C | `localauthlist_full_accepted_ocpp21` | passes | passes |
| TC_D_02 | C | `localauthlist_differential_accepted_ocpp21` | passes | passes |
| TC_D_03 | C | `localauthlist_differential_removed_ocpp21` | passes | passes |
| TC_D_04 | C | `localauthlist_full_empty_ocpp21` | passes | passes |
| TC_D_08 | C | `localauthlist_version_accepted@2.1` | passes | passes |
| TC_D_09 | C | `localauthlist_version_none@2.1` | passes | passes |
| TC_E_01 | M | `transaction_start_powerpathclosed@2.1` | passes | passes |
| TC_E_02 | M | `transaction_start_energytransfer@2.1` | passes | passes |
| TC_E_03 | M | `transaction_cablefirst_accepted@2.1` | passes | passes |
| TC_E_04 | M | `transaction_tokenfirst_accepted@2.1` | passes | passes |
| TC_E_07 | M | `transaction_stop_local@2.1` | passes | passes |
| TC_E_08 | M | `transaction_stop_energytransfer@2.1` | passes | passes |
| TC_E_09 | M | `transaction_cablefirst_accepted@2.1` | passes | passes |
| TC_E_10 | M | `transaction_tokenfirst_accepted@2.1` | passes | passes |
| TC_E_11 | M | `transaction_start_datasigned@2.1` | passes | passes |
| TC_E_12 | M | `transaction_start_parkingbay@2.1` | passes | passes |
| TC_E_14 | M | `transaction_cablefirst_accepted@2.1` | passes | passes |
| TC_E_15 | M | `transaction_stop_local@2.1` | passes | passes |
| TC_E_16 | M | `transaction_deauthorized_token@2.1` | passes | passes |
| TC_E_17 | M | `transaction_stop_evdisconnected@2.1` | passes | passes |
| TC_E_19 | M | `transaction_start_parkingbay@2.1` | passes | passes |
| TC_E_20 | M | `transaction_stop_evdisconnected@2.1` | passes | passes |
| TC_E_21 | M | `transaction_stop_remote@2.1` | passes | passes |
| TC_E_22 | M | `transaction_stop_byev@2.1` | passes | passes |
| TC_E_26 | M | `transaction_evside_reconnected@2.1` | passes | passes |
| TC_E_29 | C | `transactionstatus_ongoing_queued@2.1` | passes | passes |
| TC_E_30 | C | `transactionstatus_ongoing_empty@2.1` | passes | passes |
| TC_E_31 | C | `transactionstatus_ended_queued@2.1` | passes | passes |
| TC_E_33 | C | `transactionstatus_station_queued@2.1` | passes | passes |
| TC_E_34 | C | `transactionstatus_station_empty@2.1` | passes | passes |
| TC_E_38 | M | `transaction_ev_notready@2.1` | passes | passes |
| TC_E_39 | M | `transaction_deauthorized_timeout@2.1` | passes | passes |
| TC_E_53 | M | `transaction_sequence_restarted@2.1` | passes | passes |
| TC_E_102 | C | `transactionlimit_energy_both` | no endpoint | passes |
| TC_E_106 | M | `transactionlimit_energy_station` | passes | passes |
| TC_E_107 | M | `transactionlimit_time_station` | passes | passes |
| TC_E_108 | M | `transactionlimit_cost_station` | discrepancy | passes |
| TC_E_109 | C | `transactionlimit_cost_csms` | no endpoint | passes |
| TC_E_110 | C | `transactionlimit_energy_csms` | no endpoint | passes |
| TC_E_111 | C | `transactionlimit_time_csms` | no endpoint | passes |
| TC_E_113 | M | `transaction_resume_powerfailure` | passes | passes |
| TC_F_01 | M | `remotestart_cablefirst_accepted@2.1` | passes | passes |
| TC_F_02 | M | `remotestart_authorize_accepted@2.1` | passes | passes |
| TC_F_03 | M | `remotestart_remotefirst_accepted@2.1` | passes | passes |
| TC_F_04 | M | `remotestart_cable_timeout@2.1` | passes | passes |
| TC_F_06 | C | `connector_unlock_unlocked@2.1` | passes | passes |
| TC_F_11 | C | `triggermessage_metervalues_evse@2.1` | passes | passes |
| TC_F_12 | C | `triggermessage_metervalues_station@2.1` | passes | passes |
| TC_F_13 | C | `triggermessage_transactionevent_evse@2.1` | passes | passes |
| TC_F_14 | C | `triggermessage_transactionevent_station@2.1` | passes | passes |
| TC_F_15 | C | `triggermessage_logstatus_idle@2.1` | passes | passes |
| TC_F_18 | C | `triggermessage_firmwarestatus_idle@2.1` | passes | passes |
| TC_F_20 | M | `triggermessage_heartbeat_accepted@2.1` | passes | passes |
| TC_F_23 | C | `triggermessage_statusnotification_available@2.1` | passes | passes |
| TC_F_24 | C | `triggermessage_statusnotification_occupied@2.1` | passes | passes |
| TC_F_27 | M | `triggermessage_unsupported_notimplemented@2.1` | passes | passes |
| TC_F_100 | C | `triggermessage_customtrigger_accepted` | discrepancy | passes |
| TC_G_03 | M | `evse_changeavailability_inoperative@2.1` | passes | passes |
| TC_G_04 | M | `evse_changeavailability_operative@2.1` | passes | passes |
| TC_G_05 | M | `chargingstation_changeavailability_inoperative@2.1` | passes | passes |
| TC_G_06 | M | `chargingstation_changeavailability_operative@2.1` | passes | passes |
| TC_G_07 | M | `connector_changeavailability_inoperative@2.1` | passes | passes |
| TC_G_08 | M | `connector_changeavailability_operative@2.1` | passes | passes |
| TC_G_11 | M | `evse_changeavailability_scheduled@2.1` | passes | passes |
| TC_G_14 | M | `chargingstation_changeavailability_scheduled@2.1` | passes | passes |
| TC_G_17 | M | `connector_changeavailability_scheduled@2.1` | passes | passes |
| TC_G_20 | M | `connector_lock_problem@2.1` | passes | passes |
| TC_H_01 | C | `reservation_evse_accepted@2.1` | passes | passes |
| TC_H_07 | C | `reservation_evse_expired@2.1` | passes | passes |
| TC_H_08 | C | `reservation_station_accepted@2.1` | passes | passes |
| TC_H_14 | C | `reservation_station_full@2.1` | passes | passes |
| TC_H_15 | C | `reservation_connectortype_accepted@2.1` | passes | passes |
| TC_H_17 | C | `reservation_cancel_accepted@2.1` | passes | passes |
| TC_H_19 | C | `reservation_group_accepted@2.1` | passes | passes |
| TC_H_20 | C | `reservation_evse_removed@2.1` | passes | passes |
| TC_H_22 | C | `reservation_evse_rejected@2.1` | passes | passes |
| TC_I_01 | C | `cost_running_updated@2.1` | passes | passes |
| TC_I_02 | C | `cost_total_accepted@2.1` | passes | passes |
| TC_I_101 | C | `tariff_default_conditions` | no endpoint | passes |
| TC_I_102 | C | `tariff_default_toomanyelements` | passes | passes |
| TC_I_105 | C | `tariff_default_conditionnotsupported` | passes | passes |
| TC_I_106 | C | `tariff_default_evses` | no endpoint | passes |
| TC_I_109 | C | `tariff_driver_received` | no endpoint | passes |
| TC_I_110 | C | `tariff_default_cleared` | no endpoint | passes |
| TC_I_113 | C | `tariff_transaction_toomanyelements` | no endpoint | passes |
| TC_I_114 | C | `tariff_transaction_conditionnotsupported` | no endpoint | passes |
| TC_I_115 | C | `tariff_transaction_changed` | no endpoint | passes |
| TC_I_122 | C | `cost_details_reported` | no endpoint | passes |
| TC_J_01 | M | `metervalues_clock_idle@2.1` | passes | passes |
| TC_J_02 | M | `metervalues_clock_transaction@2.1` | passes | passes |
| TC_J_03 | M | `metervalues_clock_ended@2.1` | passes | passes |
| TC_J_04 | M | `metervalues_clock_ended_signed@2.1` | passes | passes |
| TC_J_07 | M | `metervalues_start_evseknown@2.1` | passes | passes |
| TC_J_08 | M | `metervalues_start_evseunknown@2.1` | passes | passes |
| TC_J_09 | M | `metervalues_sampled_updated@2.1` | passes | passes |
| TC_J_10 | M | `metervalues_sampled_ended@2.1` | passes | passes |
| TC_J_11 | M | `metervalues_sampled_ended_signed@2.1` | passes | passes |
| TC_L_01 | M | `firmwareupdate_installed_accepted@2.1` | passes | passes |
| TC_L_02 | C | `firmwareupdate_install_scheduled@2.1` | passes | passes |
| TC_L_03 | C | `firmwareupdate_download_scheduled@2.1` | passes | passes |
| TC_L_04 | M | `firmwareupdate_certificate_revoked@2.1` | passes | passes |
| TC_L_05 | M | `firmwareupdate_certificate_invalid@2.1` | passes | passes |
| TC_L_06 | M | `firmwareupdate_signature_invalid@2.1` | passes | passes |
| TC_L_07 | M | `firmwareupdate_download_failed@2.1` | passes | passes |
| TC_L_08 | M | `firmwareupdate_verification_failed@2.1` | passes | passes |
| TC_L_09 | M | `firmwareupdate_installation_failed@2.1` | passes | passes |
| TC_L_10 | M | `firmwareupdate_replaced_accepted@2.1` | passes | passes |
| TC_L_11 | M | `firmwareupdate_replaced_rejected@2.1` | passes | passes |
| TC_L_13 | M | `firmwareupdate_transaction_scheduled@2.1` | passes | passes |
| TC_M_01 | M | `cacertificate_install_csmsroot@2.1` | passes | passes |
| TC_M_02 | M | `cacertificate_install_manufacturerroot@2.1` | passes | passes |
| TC_M_05 | M | `cacertificate_install_failed@2.1` | passes | passes |
| TC_M_13 | M | `cacertificate_list_manufacturerroot@2.1` | passes | passes |
| TC_M_18 | M | `cacertificate_list_all@2.1` | passes | passes |
| TC_M_19 | M | `cacertificate_list_notfound@2.1` | passes | passes |
| TC_M_20 | M | `cacertificate_delete_accepted@2.1` | passes | passes |
| TC_M_21 | M | `cacertificate_delete_failed@2.1` | passes | passes |
| TC_N_01 | C | `monitoringreport_criteria_accepted_ocpp21` | passes | passes |
| TC_N_02 | C | `monitoringreport_component_accepted_ocpp21` | passes | passes |
| TC_N_03 | C | `monitoringreport_criteriacomponent_accepted_ocpp21` | passes | passes |
| TC_N_05 | C | `monitoringbase_set_accepted@2.1` | passes | passes |
| TC_N_08 | C | `variablemonitor_set_accepted@2.1` | passes | passes |
| TC_N_16 | C | `monitoringlevel_set_accepted@2.1` | passes | passes |
| TC_N_17 | C | `monitoringlevel_set_rejected@2.1` | passes | passes |
| TC_N_18 | C | `variablemonitor_clear_split@2.1` | passes | passes |
| TC_N_21 | C | `monitoringevent_hardwired_accepted@2.1` | passes | passes |
| TC_N_24 | C | `monitoringevent_periodic_repeated@2.1` | passes | passes |
| TC_N_25 | M | `log_diagnostics_uploaded@2.1` | passes | passes |
| TC_N_27 | M | `customerinformation_report_accepted@2.1` | passes | passes |
| TC_N_28 | M | `customerinformation_report_empty@2.1` | passes | passes |
| TC_N_29 | M | `customerinformation_report_rejected@2.1` | passes | passes |
| TC_N_30 | M | `customerinformation_clearreport_accepted@2.1` | passes | passes |
| TC_N_31 | M | `customerinformation_clearreport_empty@2.1` | passes | passes |
| TC_N_32 | M | `customerinformation_clear_accepted@2.1` | passes | passes |
| TC_N_34 | M | `log_diagnostics_rejected@2.1` | passes | passes |
| TC_N_35 | M | `log_security_uploaded@2.1` | passes | passes |
| TC_N_36 | M | `log_diagnostics_replaced@2.1` | passes | passes |
| TC_N_44 | C | `variablemonitor_clear_rejected@2.1` | passes | passes |
| TC_N_46 | C | `customerinformation_clear_localauthlist_ocpp21` | discrepancy | passes |
| TC_N_47 | C | `monitoringreport_all_accepted_ocpp21` | passes | passes |
| TC_N_49 | C | `monitoringevent_threshold_cleared@2.1` | passes | passes |
| TC_N_50 | C | `monitoringevent_periodic_accepted@2.1` | passes | passes |
| TC_N_60 | C | `monitoringreport_criterialist_accepted_ocpp21` | passes | passes |
| TC_N_62 | C | `customerinformation_identifier_accepted@2.1` | passes | passes |
| TC_N_100 | C | `log_datacollector_uploaded` | discrepancy | passes |
| TC_N_102 | M | `log_http_authenticated` | passes | passes |
| TC_N_103 | M | `log_https_authenticated` | passes | passes |
| TC_N_104 | C | `monitoringreport_targetdelta_accepted` | passes | passes |
| TC_N_105 | C | `eventstream_periodic_accepted` | discrepancy | passes |
| TC_N_107 | C | `eventstream_list_accepted` | no endpoint | passes |
| TC_O_01 | C | `displaymessage_set_accepted@2.1` | passes | passes |
| TC_O_02 | C | `displaymessage_get_all@2.1` | discrepancy | passes |
| TC_O_03 | C | `displaymessage_get_none@2.1` | passes | passes |
| TC_O_04 | C | `displaymessage_clear_accepted@2.1` | passes | passes |
| TC_O_05 | C | `displaymessage_clear_unknown@2.1` | passes | passes |
| TC_O_06 | C | `displaymessage_transaction_accepted@2.1` | passes | passes |
| TC_O_07 | C | `displaymessage_get_id@2.1` | passes | passes |
| TC_O_08 | C | `displaymessage_get_priority@2.1` | passes | passes |
| TC_O_09 | C | `displaymessage_get_state@2.1` | passes | passes |
| TC_O_10 | C | `displaymessage_transaction_unknown@2.1` | passes | passes |
| TC_O_12 | C | `displaymessage_replace_accepted@2.1` | passes | passes |
| TC_O_13 | C | `displaymessage_starttime_accepted@2.1` | passes | passes |
| TC_O_14 | C | `displaymessage_endtime_accepted@2.1` | passes | passes |
| TC_O_17 | C | `displaymessage_priority_notsupported@2.1` | passes | passes |
| TC_O_18 | C | `displaymessage_state_notsupported@2.1` | passes | passes |
| TC_O_19 | C | `displaymessage_format_notsupported@2.1` | passes | passes |
| TC_O_26 | C | `displaymessage_set_rejected@2.1` | passes | passes |
| TC_O_27 | C | `displaymessage_transaction_starttime@2.1` | passes | passes |
| TC_O_28 | C | `displaymessage_transaction_endtime@2.1` | passes | passes |
| TC_O_100 | C | `displaymessage_language_notsupported` | passes | passes |
| TC_O_101 | C | `displaymessage_languages_accepted` | passes | passes |
| TC_P_02 | M | `datatransfer_vendor_refused@2.1` | passes | passes |
| TC_P_03 | M | `customdata_received_accepted@2.1` | passes | passes |
| TC_S_102 | C | `batteryswap_remote_rejected` | no endpoint | passes |
| TC_S_103 | C | `batteryswap_remote_accepted` | discrepancy | passes |

## Advanced Security

| Test case | Mandatory | Story | CitrineOS | Engine |
| --- | --- | --- | --- | --- |
| TC_A_07 | M | `chargingstation_clientcertificate_accepted@2.1` | passes | passes |
| TC_A_08 | M | `chargingstation_clientcertificate_refused@2.1`, `chargingstation_clientcertificate_invalid@2.1` | passes | passes |
| TC_A_11 | M | `stationcertificate_renew_accepted@2.1` | passes | passes |
| TC_A_14 | M | `stationcertificate_renew_rejected@2.1` | passes | passes |
| TC_A_111 | M | `stationcertificate_renew_requestid` | passes | passes |

## Smart Charging

| Test case | Mandatory | Story | CitrineOS | Engine |
| --- | --- | --- | --- | --- |
| TC_E_117 | M | `chargingprofile_resume_powerfailure` | discrepancy | passes |
| TC_K_01 | M | `chargingprofile_txdefault_evse@2.1` | discrepancy | passes |
| TC_K_03 | M | `chargingprofile_stationmax_accepted@2.1` | discrepancy | passes |
| TC_K_04 | M | `chargingprofile_replace_accepted@2.1` | discrepancy | passes |
| TC_K_05 | M | `chargingprofile_clear_id@2.1` | discrepancy | passes |
| TC_K_06 | M | `chargingprofile_clear_criteria@2.1` | passes | passes |
| TC_K_08 | M | `chargingprofile_clear_unknown@2.1` | passes | passes |
| TC_K_10 | C | `chargingprofile_txdefault_station@2.1` | discrepancy | passes |
| TC_K_15 | M | `chargingprofile_set_notsupported@2.1` | discrepancy | passes |
| TC_K_19 | M | `chargingprofile_recurring_accepted@2.1` | discrepancy | passes |
| TC_K_29 | M | `chargingprofiles_get_station@2.1` | discrepancy | passes |
| TC_K_30 | M | `chargingprofiles_get_evse@2.1` | discrepancy | passes |
| TC_K_31 | M | `chargingprofiles_get_all@2.1` | discrepancy | passes |
| TC_K_32 | M | `chargingprofiles_get_id@2.1` | discrepancy | passes |
| TC_K_33 | M | `chargingprofiles_get_stacklevel@2.1` | discrepancy | passes |
| TC_K_34 | M | `chargingprofiles_get_limitsource@2.1` | discrepancy | passes |
| TC_K_35 | M | `chargingprofiles_get_evse@2.1` | discrepancy | passes |
| TC_K_36 | M | `chargingprofiles_get_purposelevel@2.1` | discrepancy | passes |
| TC_K_37 | M | `remotestart_chargingprofile_accepted@2.1` | discrepancy | passes |
| TC_K_43 | M | `compositeschedule_evse_accepted@2.1` | passes | passes |
| TC_K_44 | M | `compositeschedule_station_accepted@2.1` | passes | passes |
| TC_K_48 | C | `externallimit_set_notified@2.1` | passes | passes |
| TC_K_50 | C | `externallimit_cleared_idle@2.1` | passes | passes |
| TC_K_51 | C | `externallimit_cleared_transaction@2.1` | passes | passes |
| TC_K_52 | C | `externallimit_profile_reported@2.1` | discrepancy | passes |
| TC_K_60 | M | `chargingprofile_transaction_accepted@2.1` | discrepancy | passes |
| TC_K_70 | M | `chargingprofile_multiple_accepted@2.1` | discrepancy | passes |
| TC_K_100 | M | `chargingprofile_offline_invalid` | discrepancy | passes |
| TC_K_102 | C | `chargingprofile_limitatsoc_accepted` | discrepancy | passes |
| TC_K_104 | C | `chargingprofile_priority_accepted` | discrepancy | passes |
| TC_K_106 | C | `chargingprofile_localtime_delayed` | discrepancy | passes |
| TC_K_109 | C | `chargingprofile_externalconstraints_id` | discrepancy | passes |
| TC_K_118 | C | `prioritycharging_remote_activated` | no endpoint | passes |
| TC_K_121 | M | `chargingprofile_dynamic_pulled` | discrepancy | passes |
| TC_Q_111 | M | `v2x_externalsetpoint_accepted` | discrepancy | passes |
| TC_Q_112 | M | `v2x_externallimits_accepted` | discrepancy | passes |
| TC_Q_125 | M | `v2x_idle_evsesleep` | no endpoint | passes |

## ISO 15118 Support

The Smart Charging cases of this table are in the section Smart Charging too. This
profile needs them, and here TC_K_10 is mandatory.

| Test case | Mandatory | Story | CitrineOS | Engine |
| --- | --- | --- | --- | --- |
| TC_A_12 | M | `v2gcertificate_renew_accepted_ocpp21` | passes | passes |
| TC_A_112 | M | `v2g20certificate_renew_accepted` | discrepancy | passes |
| TC_C_50 | M | `contract_hashdata_accepted@2.1` | discrepancy | passes |
| TC_C_51 | M | `contract_revoked_refused@2.1` | passes | passes |
| TC_C_52 | M | `contract_certificate_accepted@2.1` | passes | passes |
| TC_K_01 | M | `chargingprofile_txdefault_evse@2.1` | discrepancy | passes |
| TC_K_03 | M | `chargingprofile_stationmax_accepted@2.1` | discrepancy | passes |
| TC_K_04 | M | `chargingprofile_replace_accepted@2.1` | discrepancy | passes |
| TC_K_05 | M | `chargingprofile_clear_id@2.1` | discrepancy | passes |
| TC_K_06 | M | `chargingprofile_clear_criteria@2.1` | passes | passes |
| TC_K_08 | M | `chargingprofile_clear_unknown@2.1` | passes | passes |
| TC_K_10 | M | `chargingprofile_txdefault_station@2.1` | discrepancy | passes |
| TC_K_19 | M | `chargingprofile_recurring_accepted@2.1` | discrepancy | passes |
| TC_K_29 | M | `chargingprofiles_get_station@2.1` | discrepancy | passes |
| TC_K_30 | M | `chargingprofiles_get_evse@2.1` | discrepancy | passes |
| TC_K_31 | M | `chargingprofiles_get_all@2.1` | discrepancy | passes |
| TC_K_32 | M | `chargingprofiles_get_id@2.1` | discrepancy | passes |
| TC_K_33 | M | `chargingprofiles_get_stacklevel@2.1` | discrepancy | passes |
| TC_K_34 | M | `chargingprofiles_get_limitsource@2.1` | discrepancy | passes |
| TC_K_35 | M | `chargingprofiles_get_evse@2.1` | discrepancy | passes |
| TC_K_36 | M | `chargingprofiles_get_purposelevel@2.1` | discrepancy | passes |
| TC_K_43 | M | `compositeschedule_evse_accepted@2.1` | passes | passes |
| TC_K_44 | M | `compositeschedule_station_accepted@2.1` | passes | passes |
| TC_K_53 | M | `evneeds_schedule_accepted@2.1` | passes | passes |
| TC_K_55 | M | `evschedule_exceeding_renegotiated@2.1` | discrepancy | passes |
| TC_K_57 | M | `evneeds_renegotiated_ev@2.1` | passes | passes |
| TC_K_58 | M | `evschedule_renegotiated_csms@2.1` | discrepancy | passes |
| TC_K_59 | M | `evneeds_renegotiated_again@2.1` | discrepancy | passes |
| TC_K_60 | M | `chargingprofile_transaction_accepted@2.1` | discrepancy | passes |
| TC_K_113 | M | `evschedule_renegotiated_csms_iso20` | no endpoint | passes |
| TC_K_114 | M | `evneeds_scheduledcontrol_renegotiated` | no endpoint | passes |
| TC_K_115 | M | `evneeds_dynamiccontrol_accepted` | no endpoint | passes |
| TC_K_117 | M | `evneeds_dynamiccontrol_adjusted` | no endpoint | passes |
| TC_K_126 | M | `evneeds_dynamiccontrol_noprofile` | no endpoint | passes |
| TC_M_03 | M | `cacertificate_install_v2groot@2.1` | passes | passes |
| TC_M_04 | M | `cacertificate_install_moroot@2.1` | passes | passes |
| TC_M_14 | M | `cacertificate_list_v2groot@2.1` | passes | passes |
| TC_M_15 | M | `cacertificate_list_v2gchain@2.1` | passes | passes |
| TC_M_16 | M | `cacertificate_list_moroot@2.1` | passes | passes |
| TC_M_24 | M | `certificatestatus_subca_accepted@2.1` | passes | passes |
| TC_M_26 | M | `evcertificate_install_accepted@2.1` | passes | passes |
| TC_M_28 | M | `evcertificate_update_accepted@2.1` | passes | passes |
| TC_M_100 | M | `evcertificate_install_multiple` | discrepancy | passes |
| TC_M_101 | M | `cacertificate_install_oemroot` | discrepancy | passes |
| TC_N_63 | C | `customerinformation_certificate_cleared@2.1` | passes | passes |

## Bidirectional Power Transfer

| Test case | Mandatory | Story | CitrineOS | Engine |
| --- | --- | --- | --- | --- |
| TC_B_116 | M | `chargingstation_reset_resume_profile` | discrepancy | passes |
| TC_K_101 | M | `v2x_operationmode_idle` | no endpoint | passes |
| TC_Q_103 | C | `v2x_needs_notallowed` | no endpoint | passes |
| TC_Q_107 | C | `v2x_chargingonly_upgraded` | no endpoint | passes |
| TC_Q_108 | C | `v2x_centralsetpoint_accepted` | no endpoint | passes |
| TC_Q_109 | M | `v2x_dynamicprofile_pushed` | discrepancy | passes |
| TC_Q_110 | M | `v2x_dynamicprofile_pulled` | discrepancy | passes |
| TC_Q_117 | C | `v2x_centralfrequency_pushed` | discrepancy | passes |
| TC_Q_120 | C | `v2x_localfrequency_afrr` | discrepancy | passes |
| TC_Q_121 | C | `v2x_localfrequency_transaction` | no endpoint | passes |
| TC_Q_124 | M | `v2x_localloadbalancing_accepted` | discrepancy | passes |

## DER Control

| Test case | Mandatory | Story | CitrineOS | Engine |
| --- | --- | --- | --- | --- |
| TC_R_107 | M | `dercontrol_set_reported` | no endpoint | passes |
| TC_R_108 | M | `deralarm_undervoltage_reported` | discrepancy | passes |

`dercontrol_set_reported` differs from step 9 of TC_R_107 in one value: it sends
`EnterService` as a default control, because R04.FR.14 allows nothing else
(D-023 in [discrepancies.md](discrepancies.md)).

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
| Smart Charging | 21 | 1 | 22 |
| ISO 15118 Support | 36 | 1 | 37 |
| All | 146 | 85 | 231 |

A case that two profiles need counts once in the last row. TC_K_10 is conditional
for Smart Charging and mandatory for ISO 15118 Support.
The engine covers every conditional case.

The engine results come from runs `18f4df955892acdf`,
`18f4df9d2b43d489`, `18f4df96d3abfade`, `18f4df9538f766d0`,
`18f4e0364128ebd0` and `18f4df9706e5c1af`.
The CitrineOS results come from runs `18f4df70e07a075f`,
`18f4df782bd5eda8`, `18f4df75f21c4d74`, `18f4df729328ab6f`,
`18f4df7926202482` and `18f4df83154ec94d`.
A case passes when all its stories pass in all these runs.

## Core

| Test case | Profile | Mandatory | Story | CitrineOS | Engine |
| --- | --- | --- | --- | --- | --- |
| TC_A_01 | Core | M | `chargingstation_basicauth_accepted` | passes | passes |
| TC_A_02 | Core | M | `chargingstation_basicauth_accepted` | passes | passes |
| TC_A_03 | Core | M | `chargingstation_basicauth_accepted` | passes | passes |
| TC_A_04 | Core | M | `chargingstation_tls_accepted` | passes | passes |
| TC_A_06 | Core | M | `chargingstation_tls_version_refused` | passes | passes |
| TC_A_09 | Core | M | `basicauthpassword_update_accepted` | passes | passes |
| TC_A_10 | Core | M | `basicauthpassword_update_rejected` | passes | passes |
| TC_A_19 | Core | C | `securityprofile_upgrade_accepted` | discrepancy | passes |
| TC_B_01 | Core | M | `chargingstation_boot_accepted` | passes | passes |
| TC_B_02 | Core | C | `chargingstation_boot_pending` | passes | passes |
| TC_B_06 | Core | M | `variables_get_single_accepted` | passes | passes |
| TC_B_07 | Core | C | `variables_get_multiple_accepted` | passes | passes |
| TC_B_09 | Core | M | `variables_set_single_accepted` | passes | passes |
| TC_B_10 | Core | C | `variables_set_multiple_accepted` | passes | passes |
| TC_B_12 | Core | C | `basereport_configuration_accepted` | passes | passes |
| TC_B_13 | Core | C | `basereport_full_accepted` | passes | passes |
| TC_B_18 | Core | C | `customreport_component_accepted` | passes | passes |
| TC_B_20 | Core | M | `chargingstation_reset_onidle_accepted` | passes | passes |
| TC_B_21 | Core | M | `chargingstation_reset_onidle_scheduled` | passes | passes |
| TC_B_22 | Core | M | `chargingstation_reset_immediate_accepted` | passes | passes |
| TC_B_25 | Core | C | `evse_reset_onidle_accepted` | passes | passes |
| TC_B_26 | Core | C | `evse_reset_onidle_scheduled` | passes | passes |
| TC_B_27 | Core | C | `evse_reset_immediate_accepted` | passes | passes |
| TC_B_30 | Core | C | `chargingstation_boot_messages_refused` | passes | passes |
| TC_B_31 | Core | C | `chargingstation_boot_triggered` | passes | passes |
| TC_B_42 | Core | M | `networkprofile_set_accepted` | passes | passes |
| TC_B_44 | Core | M | `networkprofile_set_failed` | passes | passes |
| TC_B_58 | Core | M | `chargingstation_subprotocol_negotiated` | passes | passes |
| TC_C_02 | Core | M | `idtoken_unknown_refused` | passes | passes |
| TC_C_06 | Core | M | `idtoken_blocked_refused` | passes | passes |
| TC_C_07 | Core | M | `idtoken_expired_refused` | passes | passes |
| TC_C_08 | Core | M | `transaction_cachedtoken_accepted` | passes | passes |
| TC_C_20 | Core | M | `transaction_cachedtoken_refused` | passes | passes |
| TC_C_37 | Core | M | `authorizationcache_clear_accepted` | passes | passes |
| TC_C_38 | Core | M | `authorizationcache_clear_rejected` | passes | passes |
| TC_C_39 | Core | M | `idtoken_group_accepted` | passes | passes |
| TC_C_40 | Core | C | `localauthlist_group_accepted` | passes | passes |
| TC_C_43 | Core | C | `localauthlist_group_confirmed` | passes | passes |
| TC_C_47 | Core | M | `masterpass_stop_all_accepted` | passes | passes |
| TC_C_48 | Core | M | `masterpass_stop_one_accepted` | passes | passes |
| TC_C_49 | Core | M | `masterpass_stop_all_accepted` | passes | passes |
| TC_D_01 | Core | C | `localauthlist_full_accepted` | passes | passes |
| TC_D_02 | Core | C | `localauthlist_differential_accepted` | passes | passes |
| TC_D_03 | Core | C | `localauthlist_differential_removed` | passes | passes |
| TC_D_04 | Core | C | `localauthlist_full_empty` | passes | passes |
| TC_D_08 | Core | C | `localauthlist_version_accepted` | passes | passes |
| TC_D_09 | Core | C | `localauthlist_version_none` | passes | passes |
| TC_E_01 | Core | M | `transaction_start_powerpathclosed` | passes | passes |
| TC_E_02 | Core | M | `transaction_start_energytransfer` | passes | passes |
| TC_E_03 | Core | M | `transaction_cablefirst_accepted` | passes | passes |
| TC_E_04 | Core | M | `transaction_tokenfirst_accepted` | passes | passes |
| TC_E_07 | Core | M | `transaction_stop_local` | passes | passes |
| TC_E_08 | Core | M | `transaction_stop_energytransfer` | passes | passes |
| TC_E_09 | Core | M | `transaction_cablefirst_accepted` | passes | passes |
| TC_E_10 | Core | M | `transaction_tokenfirst_accepted` | passes | passes |
| TC_E_11 | Core | M | `transaction_start_datasigned` | passes | passes |
| TC_E_12 | Core | M | `transaction_start_parkingbay` | passes | passes |
| TC_E_14 | Core | M | `transaction_cablefirst_accepted` | passes | passes |
| TC_E_15 | Core | M | `transaction_stop_local` | passes | passes |
| TC_E_16 | Core | M | `transaction_deauthorized_token` | passes | passes |
| TC_E_17 | Core | M | `transaction_stop_evdisconnected` | passes | passes |
| TC_E_19 | Core | M | `transaction_start_parkingbay` | passes | passes |
| TC_E_20 | Core | M | `transaction_stop_evdisconnected` | passes | passes |
| TC_E_21 | Core | M | `transaction_stop_remote` | passes | passes |
| TC_E_22 | Core | M | `transaction_stop_byev` | passes | passes |
| TC_E_26 | Core | M | `transaction_evside_reconnected` | passes | passes |
| TC_E_29 | Core | C | `transactionstatus_ongoing_queued` | passes | passes |
| TC_E_30 | Core | C | `transactionstatus_ongoing_empty` | passes | passes |
| TC_E_31 | Core | C | `transactionstatus_ended_queued` | passes | passes |
| TC_E_33 | Core | C | `transactionstatus_station_queued` | passes | passes |
| TC_E_34 | Core | C | `transactionstatus_station_empty` | passes | passes |
| TC_E_38 | Core | M | `transaction_ev_notready` | passes | passes |
| TC_E_39 | Core | M | `transaction_deauthorized_timeout` | passes | passes |
| TC_E_53 | Core | M | `transaction_sequence_restarted` | passes | passes |
| TC_F_01 | Core | M | `remotestart_cablefirst_accepted` | passes | passes |
| TC_F_02 | Core | M | `remotestart_authorize_accepted` | passes | passes |
| TC_F_03 | Core | M | `remotestart_remotefirst_accepted` | passes | passes |
| TC_F_04 | Core | M | `remotestart_cable_timeout` | passes | passes |
| TC_F_06 | Core | C | `connector_unlock_unlocked` | passes | passes |
| TC_F_11 | Core | C | `triggermessage_metervalues_evse` | passes | passes |
| TC_F_12 | Core | C | `triggermessage_metervalues_station` | passes | passes |
| TC_F_13 | Core | C | `triggermessage_transactionevent_evse` | passes | passes |
| TC_F_14 | Core | C | `triggermessage_transactionevent_station` | passes | passes |
| TC_F_15 | Core | C | `triggermessage_logstatus_idle` | passes | passes |
| TC_F_18 | Core | C | `triggermessage_firmwarestatus_idle` | passes | passes |
| TC_F_20 | Core | M | `triggermessage_heartbeat_accepted` | passes | passes |
| TC_F_23 | Core | C | `triggermessage_statusnotification_available` | passes | passes |
| TC_F_24 | Core | C | `triggermessage_statusnotification_occupied` | passes | passes |
| TC_F_27 | Core | M | `triggermessage_unsupported_notimplemented` | passes | passes |
| TC_G_03 | Core | M | `evse_changeavailability_inoperative` | passes | passes |
| TC_G_04 | Core | M | `evse_changeavailability_operative` | passes | passes |
| TC_G_05 | Core | M | `chargingstation_changeavailability_inoperative` | passes | passes |
| TC_G_06 | Core | M | `chargingstation_changeavailability_operative` | passes | passes |
| TC_G_07 | Core | M | `connector_changeavailability_inoperative` | passes | passes |
| TC_G_08 | Core | M | `connector_changeavailability_operative` | passes | passes |
| TC_G_11 | Core | M | `evse_changeavailability_scheduled` | passes | passes |
| TC_G_14 | Core | M | `chargingstation_changeavailability_scheduled` | passes | passes |
| TC_G_17 | Core | M | `connector_changeavailability_scheduled` | passes | passes |
| TC_G_20 | Core | M | `connector_lock_problem` | passes | passes |
| TC_H_01 | Core | C | `reservation_evse_accepted` | passes | passes |
| TC_H_07 | Core | C | `reservation_evse_expired` | passes | passes |
| TC_H_08 | Core | C | `reservation_station_accepted` | passes | passes |
| TC_H_14 | Core | C | `reservation_station_full` | passes | passes |
| TC_H_15 | Core | C | `reservation_connectortype_accepted` | passes | passes |
| TC_H_17 | Core | C | `reservation_cancel_accepted` | passes | passes |
| TC_H_19 | Core | C | `reservation_group_accepted` | passes | passes |
| TC_H_20 | Core | C | `reservation_evse_removed` | passes | passes |
| TC_H_22 | Core | C | `reservation_evse_rejected` | passes | passes |
| TC_I_01 | Core | C | `cost_running_updated` | passes | passes |
| TC_I_02 | Core | C | `cost_total_accepted` | passes | passes |
| TC_J_01 | Core | M | `metervalues_clock_idle` | passes | passes |
| TC_J_02 | Core | M | `metervalues_clock_transaction` | passes | passes |
| TC_J_03 | Core | M | `metervalues_clock_ended` | passes | passes |
| TC_J_04 | Core | M | `metervalues_clock_ended_signed` | passes | passes |
| TC_J_07 | Core | M | `metervalues_start_evseknown` | passes | passes |
| TC_J_08 | Core | M | `metervalues_start_evseunknown` | passes | passes |
| TC_J_09 | Core | M | `metervalues_sampled_updated` | passes | passes |
| TC_J_10 | Core | M | `metervalues_sampled_ended` | passes | passes |
| TC_J_11 | Core | M | `metervalues_sampled_ended_signed` | passes | passes |
| TC_L_01 | Core | M | `firmwareupdate_installed_accepted` | passes | passes |
| TC_L_02 | Core | C | `firmwareupdate_install_scheduled` | passes | passes |
| TC_L_03 | Core | C | `firmwareupdate_download_scheduled` | passes | passes |
| TC_L_04 | Core | M | `firmwareupdate_certificate_revoked` | passes | passes |
| TC_L_05 | Core | M | `firmwareupdate_certificate_invalid` | passes | passes |
| TC_L_06 | Core | M | `firmwareupdate_signature_invalid` | passes | passes |
| TC_L_07 | Core | M | `firmwareupdate_download_failed` | passes | passes |
| TC_L_08 | Core | M | `firmwareupdate_verification_failed` | passes | passes |
| TC_L_09 | Core | M | `firmwareupdate_installation_failed` | passes | passes |
| TC_L_10 | Core | M | `firmwareupdate_replaced_accepted` | passes | passes |
| TC_L_11 | Core | M | `firmwareupdate_replaced_rejected` | passes | passes |
| TC_L_13 | Core | M | `firmwareupdate_transaction_scheduled` | passes | passes |
| TC_M_01 | Core | M | `cacertificate_install_csmsroot` | passes | passes |
| TC_M_02 | Core | M | `cacertificate_install_manufacturerroot` | passes | passes |
| TC_M_05 | Core | M | `cacertificate_install_failed` | passes | passes |
| TC_M_13 | Core | M | `cacertificate_list_manufacturerroot` | passes | passes |
| TC_M_18 | Core | M | `cacertificate_list_all` | passes | passes |
| TC_M_19 | Core | M | `cacertificate_list_notfound` | passes | passes |
| TC_M_20 | Core | M | `cacertificate_delete_accepted` | passes | passes |
| TC_M_21 | Core | M | `cacertificate_delete_failed` | passes | passes |
| TC_N_01 | Core | C | `monitoringreport_criteria_accepted` | passes | passes |
| TC_N_02 | Core | C | `monitoringreport_component_accepted` | passes | passes |
| TC_N_03 | Core | C | `monitoringreport_criteriacomponent_accepted` | passes | passes |
| TC_N_05 | Core | C | `monitoringbase_set_accepted` | passes | passes |
| TC_N_08 | Core | C | `variablemonitor_set_accepted` | passes | passes |
| TC_N_16 | Core | C | `monitoringlevel_set_accepted` | passes | passes |
| TC_N_17 | Core | C | `monitoringlevel_set_rejected` | passes | passes |
| TC_N_18 | Core | C | `variablemonitor_clear_split` | discrepancy | passes |
| TC_N_21 | Core | C | `monitoringevent_hardwired_accepted` | passes | passes |
| TC_N_24 | Core | C | `monitoringevent_periodic_repeated` | passes | passes |
| TC_N_25 | Core | M | `log_diagnostics_uploaded` | passes | passes |
| TC_N_27 | Core | M | `customerinformation_report_accepted` | passes | passes |
| TC_N_28 | Core | M | `customerinformation_report_empty` | passes | passes |
| TC_N_29 | Core | M | `customerinformation_report_rejected` | passes | passes |
| TC_N_30 | Core | M | `customerinformation_clearreport_accepted` | passes | passes |
| TC_N_31 | Core | M | `customerinformation_clearreport_empty` | passes | passes |
| TC_N_32 | Core | M | `customerinformation_clear_accepted` | passes | passes |
| TC_N_34 | Core | M | `log_diagnostics_rejected` | passes | passes |
| TC_N_35 | Core | M | `log_security_uploaded` | passes | passes |
| TC_N_36 | Core | M | `log_diagnostics_replaced` | passes | passes |
| TC_N_44 | Core | C | `variablemonitor_clear_rejected` | passes | passes |
| TC_N_46 | Core | C | `customerinformation_clear_localauthlist` | passes | passes |
| TC_N_47 | Core | C | `monitoringreport_all_accepted` | passes | passes |
| TC_N_49 | Core | C | `monitoringevent_threshold_cleared` | passes | passes |
| TC_N_50 | Core | C | `monitoringevent_periodic_accepted` | passes | passes |
| TC_N_60 | Core | C | `monitoringreport_criterialist_accepted` | passes | passes |
| TC_N_62 | Core | C | `customerinformation_identifier_accepted` | passes | passes |
| TC_O_01 | Core | C | `displaymessage_set_accepted` | passes | passes |
| TC_O_02 | Core | C | `displaymessage_get_all` | discrepancy | passes |
| TC_O_03 | Core | C | `displaymessage_get_none` | passes | passes |
| TC_O_04 | Core | C | `displaymessage_clear_accepted` | passes | passes |
| TC_O_05 | Core | C | `displaymessage_clear_unknown` | passes | passes |
| TC_O_06 | Core | C | `displaymessage_transaction_accepted` | passes | passes |
| TC_O_07 | Core | C | `displaymessage_get_id` | passes | passes |
| TC_O_08 | Core | C | `displaymessage_get_priority` | passes | passes |
| TC_O_09 | Core | C | `displaymessage_get_state` | passes | passes |
| TC_O_10 | Core | C | `displaymessage_transaction_unknown` | passes | passes |
| TC_O_12 | Core | C | `displaymessage_replace_accepted` | passes | passes |
| TC_O_13 | Core | C | `displaymessage_starttime_accepted` | passes | passes |
| TC_O_14 | Core | C | `displaymessage_endtime_accepted` | passes | passes |
| TC_O_17 | Core | C | `displaymessage_priority_notsupported` | passes | passes |
| TC_O_18 | Core | C | `displaymessage_state_notsupported` | passes | passes |
| TC_O_19 | Core | C | `displaymessage_format_notsupported` | passes | passes |
| TC_O_26 | Core | C | `displaymessage_set_rejected` | passes | passes |
| TC_O_27 | Core | C | `displaymessage_transaction_starttime` | passes | passes |
| TC_O_28 | Core | C | `displaymessage_transaction_endtime` | passes | passes |
| TC_P_02 | Core | M | `datatransfer_vendor_refused` | passes | passes |
| TC_P_03 | Core | M | `customdata_received_accepted` | passes | passes |

## Advanced Security

| Test case | Profile | Mandatory | Story | CitrineOS | Engine |
| --- | --- | --- | --- | --- | --- |
| TC_A_07 | Advanced Security | M | `chargingstation_clientcertificate_accepted` | passes | passes |
| TC_A_08 | Advanced Security | M | `chargingstation_clientcertificate_refused`, `chargingstation_clientcertificate_invalid` | passes | passes |
| TC_A_11 | Advanced Security | M | `stationcertificate_renew_accepted` | passes | passes |
| TC_A_14 | Advanced Security | M | `stationcertificate_renew_rejected` | passes | passes |

In TC_A_11 and TC_A_14, CitrineOS accepts the SignCertificateRequest, but
sends no CertificateSignedRequest within 60 seconds. The rig gives CitrineOS no
Certificate Authority, so these two are not in the discrepancy log. In the
engine rig, the reference CSMS signs the certificate.

## Smart Charging

| Test case | Profile | Mandatory | Story | CitrineOS | Engine |
| --- | --- | --- | --- | --- | --- |
| TC_K_01 | Smart Charging | M | `chargingprofile_txdefault_evse` | discrepancy | passes |
| TC_K_03 | Smart Charging | M | `chargingprofile_stationmax_accepted` | discrepancy | passes |
| TC_K_04 | Smart Charging | M | `chargingprofile_replace_accepted` | discrepancy | passes |
| TC_K_05 | Smart Charging | M | `chargingprofile_clear_id` | discrepancy | passes |
| TC_K_06 | Smart Charging | M | `chargingprofile_clear_criteria` | passes | passes |
| TC_K_08 | Smart Charging | M | `chargingprofile_clear_unknown` | passes | passes |
| TC_K_10 | Smart Charging | C | `chargingprofile_txdefault_station` | discrepancy | passes |
| TC_K_15 | Smart Charging | M | `chargingprofile_set_notsupported` | discrepancy | passes |
| TC_K_19 | Smart Charging | M | `chargingprofile_recurring_accepted` | discrepancy | passes |
| TC_K_29 | Smart Charging | M | `chargingprofiles_get_station` | discrepancy | passes |
| TC_K_30 | Smart Charging | M | `chargingprofiles_get_evse` | discrepancy | passes |
| TC_K_31 | Smart Charging | M | `chargingprofiles_get_all` | discrepancy | passes |
| TC_K_32 | Smart Charging | M | `chargingprofiles_get_id` | discrepancy | passes |
| TC_K_33 | Smart Charging | M | `chargingprofiles_get_stacklevel` | discrepancy | passes |
| TC_K_34 | Smart Charging | M | `chargingprofiles_get_limitsource` | discrepancy | passes |
| TC_K_35 | Smart Charging | M | `chargingprofiles_get_evse` | discrepancy | passes |
| TC_K_36 | Smart Charging | M | `chargingprofiles_get_purposelevel` | discrepancy | passes |
| TC_K_37 | Smart Charging | M | `remotestart_chargingprofile_accepted` | discrepancy | passes |
| TC_K_43 | Smart Charging | M | `compositeschedule_evse_accepted` | passes | passes |
| TC_K_44 | Smart Charging | M | `compositeschedule_station_accepted` | passes | passes |
| TC_K_60 | Smart Charging | M | `chargingprofile_transaction_accepted` | discrepancy | passes |
| TC_K_70 | Smart Charging | M | `chargingprofile_multiple_accepted` | discrepancy | passes |

### External charging limits

Part 6 has four more CSMS test cases for the charging limits of an external
system (use cases K09, K12 and K13). The list of Part 5 does not name them, so
they do not count for the certificate. The messages are part of functional
block K, and the engine supports them.

| Test case | Story | CitrineOS | Engine |
| --- | --- | --- | --- |
| TC_K_48 | `externallimit_set_notified` | passes | passes |
| TC_K_50 | `externallimit_cleared_idle` | passes | passes |
| TC_K_51 | `externallimit_cleared_transaction` | passes | passes |
| TC_K_52 | `externallimit_profile_reported` | discrepancy | passes |

## ISO 15118 Support

The section Smart Charging has the Smart Charging cases of this table too, because
both profiles need them.

| Test case | Profile | Mandatory | Story | CitrineOS | Engine |
| --- | --- | --- | --- | --- | --- |
| TC_A_12 | ISO 15118 Support | M | `v2gcertificate_renew_accepted` | story written | story written |
| TC_C_50 | ISO 15118 Support | M | `contract_hashdata_accepted` | story written | story written |
| TC_C_51 | ISO 15118 Support | M | `contract_revoked_refused` | story written | story written |
| TC_C_52 | ISO 15118 Support | M | `contract_certificate_accepted` | story written | story written |
| TC_K_01 | ISO 15118 Support | M | `chargingprofile_txdefault_evse` | discrepancy | passes |
| TC_K_03 | ISO 15118 Support | M | `chargingprofile_stationmax_accepted` | discrepancy | passes |
| TC_K_04 | ISO 15118 Support | M | `chargingprofile_replace_accepted` | discrepancy | passes |
| TC_K_05 | ISO 15118 Support | M | `chargingprofile_clear_id` | discrepancy | passes |
| TC_K_06 | ISO 15118 Support | M | `chargingprofile_clear_criteria` | passes | passes |
| TC_K_08 | ISO 15118 Support | M | `chargingprofile_clear_unknown` | passes | passes |
| TC_K_10 | ISO 15118 Support | M | `chargingprofile_txdefault_station` | discrepancy | passes |
| TC_K_19 | ISO 15118 Support | M | `chargingprofile_recurring_accepted` | discrepancy | passes |
| TC_K_29 | ISO 15118 Support | M | `chargingprofiles_get_station` | discrepancy | passes |
| TC_K_30 | ISO 15118 Support | M | `chargingprofiles_get_evse` | discrepancy | passes |
| TC_K_31 | ISO 15118 Support | M | `chargingprofiles_get_all` | discrepancy | passes |
| TC_K_32 | ISO 15118 Support | M | `chargingprofiles_get_id` | discrepancy | passes |
| TC_K_33 | ISO 15118 Support | M | `chargingprofiles_get_stacklevel` | discrepancy | passes |
| TC_K_34 | ISO 15118 Support | M | `chargingprofiles_get_limitsource` | discrepancy | passes |
| TC_K_35 | ISO 15118 Support | M | `chargingprofiles_get_evse` | discrepancy | passes |
| TC_K_36 | ISO 15118 Support | M | `chargingprofiles_get_purposelevel` | discrepancy | passes |
| TC_K_43 | ISO 15118 Support | M | `compositeschedule_evse_accepted` | passes | passes |
| TC_K_44 | ISO 15118 Support | M | `compositeschedule_station_accepted` | passes | passes |
| TC_K_53 | ISO 15118 Support | M | `evneeds_schedule_accepted` | story written | story written |
| TC_K_55 | ISO 15118 Support | M | `evschedule_exceeding_renegotiated` | story written | story written |
| TC_K_57 | ISO 15118 Support | M | `evneeds_renegotiated_ev` | story written | story written |
| TC_K_58 | ISO 15118 Support | M | `evschedule_renegotiated_csms` | story written | story written |
| TC_K_59 | ISO 15118 Support | M | `evneeds_renegotiated_again` | story written | story written |
| TC_K_60 | ISO 15118 Support | M | `chargingprofile_transaction_accepted` | discrepancy | passes |
| TC_M_03 | ISO 15118 Support | M | `cacertificate_install_v2groot` | story written | story written |
| TC_M_04 | ISO 15118 Support | M | `cacertificate_install_moroot` | story written | story written |
| TC_M_14 | ISO 15118 Support | M | `cacertificate_list_v2groot` | story written | story written |
| TC_M_15 | ISO 15118 Support | M | `cacertificate_list_v2gchain` | story written | story written |
| TC_M_16 | ISO 15118 Support | M | `cacertificate_list_moroot` | story written | story written |
| TC_M_24 | ISO 15118 Support | M | `certificatestatus_subca_accepted` | story written | story written |
| TC_M_26 | ISO 15118 Support | M | `evcertificate_install_accepted` | story written | story written |
| TC_M_28 | ISO 15118 Support | M | `evcertificate_update_accepted` | story written | story written |
| TC_N_63 | ISO 15118 Support | C | `customerinformation_certificate_cleared` | story written | story written |

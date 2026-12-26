package citrineosv1

// commandModule returns the CitrineOS module whose endpoint sends action, or
// false when CitrineOS v1.5.1 has no endpoint for it.
func commandModule(action string) (string, bool) {
	switch action {
	case "CertificateSigned", "DeleteCertificate",
		"GetInstalledCertificateIds", "InstallCertificate":
		return "certificates", true
	case "ChangeAvailability", "ClearDisplayMessage", "DataTransfer",
		"GetDisplayMessages", "PublishFirmware", "Reset",
		"SetDisplayMessage", "SetNetworkProfile", "TriggerMessage",
		"UnpublishFirmware", "UpdateFirmware":
		return "configuration", true
	case "CancelReservation", "ClearCache", "GetLocalListVersion",
		"RequestStartTransaction", "RequestStopTransaction", "ReserveNow",
		"SendLocalList", "UnlockConnector":
		return "evdriver", true
	case "ClearVariableMonitoring", "GetVariables", "SetMonitoringBase",
		"SetMonitoringLevel", "SetVariableMonitoring", "SetVariables":
		return "monitoring", true
	case "CustomerInformation", "GetBaseReport", "GetLog",
		"GetMonitoringReport", "GetReport":
		return "reporting", true
	case "ClearChargingProfile", "GetChargingProfiles",
		"GetCompositeSchedule", "SetChargingProfile":
		return "smartcharging", true
	case "CostUpdated", "GetTransactionStatus":
		return "transactions", true
	default:
		return "", false
	}
}

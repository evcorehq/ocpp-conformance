package citrineos

import "github.com/evcorehq/ocpp-conformance/control"

// CitrineOS modules (event groups) of the OCPP REST endpoints.
const (
	moduleCertificates  = "certificates"
	moduleConfiguration = "configuration"
	moduleEVDriver      = "evdriver"
	moduleMonitoring    = "monitoring"
	moduleReporting     = "reporting"
	moduleSmartCharging = "smartcharging"
	moduleTransactions  = "transactions"
)

// commandModule returns the CitrineOS module of the REST endpoint that
// sends action in an OCPP version, /ocpp/<version>/<module>/<action>. ok is
// false when CitrineOS v2.1.0 has no endpoint for action.
func commandModule(version, action string) (string, bool) {
	switch version {
	case control.Version201:
		return commandModule201(action)
	case control.Version21:
		return commandModule21(action)
	default:
		return commandModule16(action)
	}
}

// commandModule16 is commandModule for OCPP 1.6. It covers every OCPP 1.6
// message endpoint of CitrineOS v2.1.0 (citrineos-core
// packages/ocpp/src/apis/ocpp/1.6).
func commandModule16(action string) (string, bool) {
	switch action {
	case "ChangeAvailability", "ChangeConfiguration", "DataTransfer",
		"GetConfiguration", "Reset", "SignedUpdateFirmware",
		"TriggerMessage", "UpdateFirmware":
		return moduleConfiguration, true
	case "ClearCache", "GetLocalListVersion", "RemoteStartTransaction",
		"RemoteStopTransaction", "SendLocalList", "UnlockConnector":
		return moduleEVDriver, true
	case "GetDiagnostics":
		return moduleReporting, true
	case "ClearChargingProfile", "GetCompositeSchedule",
		"SetChargingProfile":
		return moduleSmartCharging, true
	default:
		return "", false
	}
}

// commandModule21 is commandModule for OCPP 2.1: the endpoints of OCPP 2.0.1,
// and two more.
func commandModule21(action string) (string, bool) {
	switch action {
	case "NotifyWebPaymentStarted":
		return moduleEVDriver, true
	case "SetDefaultTariff":
		return moduleTransactions, true
	default:
		return commandModule201(action)
	}
}

// commandModule201 is commandModule for OCPP 2.0.1.
func commandModule201(action string) (string, bool) {
	switch action {
	case "CertificateSigned", "DeleteCertificate",
		"GetInstalledCertificateIds", "InstallCertificate":
		return moduleCertificates, true
	case "ChangeAvailability", "ClearDisplayMessage", "DataTransfer",
		"GetDisplayMessages", "PublishFirmware", "Reset",
		"SetDisplayMessage", "SetNetworkProfile", "TriggerMessage",
		"UnpublishFirmware", "UpdateFirmware":
		return moduleConfiguration, true
	case "CancelReservation", "ClearCache", "GetLocalListVersion",
		"RequestStartTransaction", "RequestStopTransaction", "ReserveNow",
		"SendLocalList", "UnlockConnector":
		return moduleEVDriver, true
	case "ClearVariableMonitoring", "GetVariables", "SetMonitoringBase",
		"SetMonitoringLevel", "SetVariableMonitoring", "SetVariables":
		return moduleMonitoring, true
	case "CustomerInformation", "GetBaseReport", "GetLog",
		"GetMonitoringReport", "GetReport":
		return moduleReporting, true
	case "ClearChargingProfile", "GetChargingProfiles",
		"GetCompositeSchedule", "SetChargingProfile":
		return moduleSmartCharging, true
	case "CostUpdated", "GetTransactionStatus":
		return moduleTransactions, true
	default:
		return "", false
	}
}

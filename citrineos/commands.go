package citrineos

// CitrineOS modules (event groups) of the OCPP 1.6 REST endpoints.
const (
	moduleConfiguration = "configuration"
	moduleEVDriver      = "evdriver"
	moduleReporting     = "reporting"
	moduleSmartCharging = "smartcharging"
)

// commandModule returns the CitrineOS module of the REST endpoint that
// sends action, /ocpp/1.6/<module>/<action>. It covers every OCPP 1.6
// message endpoint of CitrineOS v2.1.0 (citrineos-core
// packages/ocpp/src/apis/ocpp/1.6). ok is false when CitrineOS v2.1.0 has
// no endpoint for action.
func commandModule(action string) (string, bool) {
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

package control

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/evcorehq/ocpp16types"
)

// Errors that a [Target] returns, wrapped or not, to choose the answer.
var (
	// ErrUnknownStation means the CSMS does not know the station.
	// The answer is 404 unknown_station.
	ErrUnknownStation = errors.New("control: unknown station")
	// ErrNotSupported means the adapter cannot do the operation for
	// this CSMS. The answer is 501 not_supported.
	ErrNotSupported = errors.New("control: not supported")
	// ErrCSMSRefused means the CSMS refused the operator request. The
	// answer is 502 csms_refused. Any other error from a [Target] gets
	// the same answer.
	ErrCSMSRefused = errors.New("control: CSMS refused the request")
	// ErrCSMSUnavailable means the adapter cannot reach the CSMS. The
	// answer is 503 csms_unavailable.
	ErrCSMSUnavailable = errors.New("control: CSMS unavailable")
)

// The OCPP versions of the contract.
const (
	Version16  = "1.6"
	Version201 = "2.0.1"
	Version21  = "2.1"
)

// Station is what the CSMS learns about a station when the station is
// registered.
type Station struct {
	// OCPPVersion is the version that the station speaks: [Version16],
	// [Version201] or [Version21].
	OCPPVersion string
	// SecurityProfile is the security profile that the station must use
	// (OCPP 1.6 Security Whitepaper section 2.1): 1, 2 or 3, or 0 for
	// none.
	SecurityProfile int
	// BasicAuthPassword is the station's password for HTTP Basic
	// authentication. It is nil when the request did not set it. In OCPP
	// 1.6 it holds the bytes of the password in hexadecimal digits
	// (Security Whitepaper, AuthorizationKey). In OCPP 2.x it is the text
	// that the station sends (Part 2, BasicAuthPassword).
	BasicAuthPassword *string
	// SerialNumber and OrganizationName are what the client certificate of
	// the station names, for security profile 3 (OCPP 1.6 Security
	// Whitepaper, A00.FR.404 and A00.FR.405). They are empty when the
	// request did not set them.
	SerialNumber     string
	OrganizationName string
}

// BootNotification is how the CSMS answers the BootNotification of one
// station (OCPP 1.6 section 6.4, BootNotification.conf; OCPP 2.x Part 2,
// BootNotificationResponse). All versions have the same statuses.
type BootNotification struct {
	// Status is the registration status the CSMS sends.
	Status ocpp16types.RegistrationStatus
	// Interval is the interval in seconds. It is nil when the request
	// did not set it; the CSMS then sends its own value.
	Interval *int
}

// IDToken is how the CSMS answers an Authorize for one id token
// (OCPP 1.6 section 7.27, IdTagInfo; OCPP 2.x Part 2, IdTokenInfoType).
type IDToken struct {
	// Status is the authorization status the CSMS sends: one of the version
	// of the token.
	Status string
	// ExpiryDate is when the token expires. It is nil when not set.
	ExpiryDate *ocpp16types.DateTime
	// Type is the type of an OCPP 2.x id token (IdTokenType). It is
	// empty for an OCPP 1.6 one, which has no type.
	Type string
	// GroupID is the group of the token: parentIdTag in OCPP 1.6, the id of
	// groupIdToken in OCPP 2.x. It is empty when not set.
	GroupID string
	// Account is what the CSMS keeps about the driver of the token in OCPP
	// 2.1, a JSON object as Octane ADR 0031 describes it: the balance of a
	// prepaid card, the tariff and the allowed energy transfer modes. It is
	// nil when not set.
	Account json.RawMessage
}

// QRCode is the scan of the QR code of an EVSE by a driver (OCPP 2.1 use case
// C25).
type QRCode struct {
	// Fault is what is wrong with the code: one of the QRCodeFault constants,
	// or empty for a valid code.
	Fault string `json:"fault"`
	// MaxEnergy, MaxCost and MaxTime are the limits in the code: in Wh, in
	// the currency, and in seconds. They are empty or 0 when the code has no
	// such limit.
	MaxEnergy json.Number `json:"maxEnergy"`
	MaxCost   json.Number `json:"maxCost"`
	MaxTime   int         `json:"maxTime"`
	EVSEID    int         `json:"evseId"`
}

// The faults of a [QRCode].
const (
	// QRCodeFaultWrongTOTP is a wrong one-time password.
	QRCodeFaultWrongTOTP = "wrong-totp"
	// QRCodeFaultNoStation is a code without the id of the station.
	QRCodeFaultNoStation = "no-station"
)

// Target is the CSMS-specific part of a control adapter. Every method
// gets values that the handler has already checked against the OCPP rules.
// Every method that does not say otherwise must be idempotent: two calls with
// the same values leave the same state.
type Target interface {
	// RegisterStation makes the station known to the CSMS. A Target that
	// cannot set a field of station returns [ErrNotSupported]; it never
	// ignores the field.
	RegisterStation(
		ctx context.Context,
		stationID string,
		station Station,
	) error
	// SetBootNotification sets how the CSMS answers the station's
	// BootNotification.
	SetBootNotification(
		ctx context.Context,
		stationID string,
		answer BootNotification,
	) error
	// ProvisionIDToken stores the id token with how the CSMS answers it.
	ProvisionIDToken(
		ctx context.Context,
		idToken string,
		token IDToken,
	) error
	// SendCommand asks the CSMS to send the action to the station with
	// the request payload. action is one that a CSMS sends in OCPP 1.6,
	// OCPP 2.0.1 or OCPP 2.1. The version of the station tells which payload
	// it is.
	SendCommand(
		ctx context.Context,
		stationID, action string,
		payload json.RawMessage,
	) error
	// LimitTransaction sets a limit of the CSMS for the transaction of the
	// station. limit is a TransactionLimitType (OCPP 2.1 use case E16).
	LimitTransaction(
		ctx context.Context,
		stationID string,
		limit json.RawMessage,
	) error
	// ProvideChargingProfiles sets whether the CSMS answers the needs of an
	// EV with a charging profile (OCPP 2.1 use cases K15 and K18).
	ProvideChargingProfiles(
		ctx context.Context,
		stationID string,
		provide bool,
	) error
	// Pay pays at a stand-alone payment terminal for the station (OCPP 2.1
	// use case C24). payment is a JSON object, as Octane ADR 0031 describes
	// it. It is not idempotent: each call is a payment.
	Pay(
		ctx context.Context,
		stationID string,
		payment json.RawMessage,
	) error
	// ScanQRCode scans the QR code of the station and pays on the web page
	// behind it (OCPP 2.1 use case C25). It returns nil when the CSMS refuses
	// the code: the messages to the station give the verdict. It is not
	// idempotent: each call is a payment.
	ScanQRCode(ctx context.Context, stationID string, code QRCode) error
}

// isCSMSAction reports whether a CSMS sends action in one of the versions of
// the contract.
func isCSMSAction(action string) bool {
	return isCentralSystemAction(action) || isCSMSAction201(action) ||
		isCSMSAction21(action)
}

// isCSMSAction201 reports whether action is an OCPP 2.0.1 action that the
// CSMS sends to a Charging Station (Part 2, section 1).
func isCSMSAction201(action string) bool {
	switch action {
	case "CancelReservation", "CertificateSigned", "ChangeAvailability",
		"ClearCache", "ClearChargingProfile", "ClearDisplayMessage",
		"ClearVariableMonitoring", "CostUpdated", "CustomerInformation",
		"DataTransfer", "DeleteCertificate", "GetBaseReport",
		"GetChargingProfiles", "GetCompositeSchedule",
		"GetDisplayMessages", "GetInstalledCertificateIds",
		"GetLocalListVersion", "GetLog", "GetMonitoringReport",
		"GetReport", "GetTransactionStatus", "GetVariables",
		"InstallCertificate", "PublishFirmware",
		"RequestStartTransaction", "RequestStopTransaction",
		"ReserveNow", "Reset", "SendLocalList", "SetChargingProfile",
		"SetDisplayMessage", "SetMonitoringBase", "SetMonitoringLevel",
		"SetNetworkProfile", "SetVariableMonitoring", "SetVariables",
		"TriggerMessage", "UnlockConnector", "UnpublishFirmware",
		"UpdateFirmware":
		return true
	default:
		return false
	}
}

// isCSMSAction21 reports whether action is one that the CSMS sends to a
// Charging Station in OCPP 2.1 (Part 2, section 1), and not in OCPP 2.0.1.
func isCSMSAction21(action string) bool {
	switch action {
	case "AFRRSignal", "AdjustPeriodicEventStream",
		"ChangeTransactionTariff", "ClearDERControl", "ClearTariffs",
		"GetCertificateChainStatus", "GetDERControl",
		"GetPeriodicEventStream", "GetTariffs",
		"NotifyAllowedEnergyTransfer", "NotifyWebPaymentStarted",
		"RequestBatterySwap", "SetDERControl", "SetDefaultTariff",
		"UpdateDynamicSchedule", "UsePriorityCharging":
		return true
	default:
		return false
	}
}

// isCentralSystemAction reports whether action is an OCPP 1.6 action that
// a Central System sends to a Charge Point: OCPP 1.6 section 5, and the
// messages of the OCPP 1.6 Security Whitepaper that the Central System
// sends.
func isCentralSystemAction(action string) bool {
	switch action {
	case "CancelReservation", "CertificateSigned", "ChangeAvailability",
		"ChangeConfiguration", "ClearCache", "ClearChargingProfile",
		"DataTransfer", "DeleteCertificate", "ExtendedTriggerMessage",
		"GetCompositeSchedule", "GetConfiguration", "GetDiagnostics",
		"GetInstalledCertificateIds", "GetLocalListVersion", "GetLog",
		"InstallCertificate", "RemoteStartTransaction",
		"RemoteStopTransaction", "ReserveNow", "Reset", "SendLocalList",
		"SetChargingProfile", "SignedUpdateFirmware", "TriggerMessage",
		"UnlockConnector", "UpdateFirmware":
		return true
	default:
		return false
	}
}

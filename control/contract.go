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

// Station is what the CSMS learns about a station when the station is
// registered.
type Station struct {
	// SecurityProfile is the security profile that the station must use
	// (OCPP 1.6 Security Whitepaper section 2.1): 1, 2 or 3, or 0 for
	// none.
	SecurityProfile int
	// BasicAuthPassword is the station's password for HTTP Basic
	// authentication (OCPP 1.6 Security Whitepaper, AuthorizationKey).
	// It is nil when the request did not set it.
	BasicAuthPassword *string
	// SerialNumber and OrganizationName are what the client certificate of
	// the station names, for security profile 3 (OCPP 1.6 Security
	// Whitepaper, A00.FR.404 and A00.FR.405). They are empty when the
	// request did not set them.
	SerialNumber     string
	OrganizationName string
}

// BootNotification is how the CSMS answers the BootNotification of one
// station (OCPP 1.6 section 6.4, BootNotification.conf).
type BootNotification struct {
	// Status is the registration status the CSMS sends.
	Status ocpp16types.RegistrationStatus
	// Interval is the interval in seconds. It is nil when the request
	// did not set it; the CSMS then sends its own value.
	Interval *int
}

// IDToken is how the CSMS answers an Authorize for one id token
// (OCPP 1.6 section 7.27, IdTagInfo).
type IDToken struct {
	// Status is the authorization status the CSMS sends.
	Status ocpp16types.AuthorizationStatus
	// ExpiryDate is when the token expires. It is nil when not set.
	ExpiryDate *ocpp16types.DateTime
	// ParentIDTag is the parent id token. It is nil when not set.
	ParentIDTag *ocpp16types.IdToken
}

// Target is the CSMS-specific part of a control adapter. Every method
// gets values that the handler has already checked against the OCPP 1.6
// rules. Every method must be idempotent: two calls with the same values
// leave the same state.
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
	// ProvisionIDToken stores the id token with its IdTagInfo.
	ProvisionIDToken(
		ctx context.Context,
		idTag ocpp16types.IdToken,
		info IDToken,
	) error
	// SendCommand asks the CSMS to send the action to the station with
	// the request payload. action is one of the OCPP 1.6 actions that a
	// Central System sends (see [CentralSystemActions]).
	SendCommand(
		ctx context.Context,
		stationID, action string,
		payload json.RawMessage,
	) error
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

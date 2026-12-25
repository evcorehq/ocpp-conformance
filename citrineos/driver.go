package citrineos

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/evcorehq/ocpp-conformance/control"
)

// The operations of OCPP 2.1 that CitrineOS v2.1.0 has no API for. A story that
// needs one is skipped.

// LimitTransaction returns [control.ErrNotSupported].
func (*Target) LimitTransaction(
	context.Context, string, json.RawMessage,
) error {
	return notInCitrineOS("a limit of a transaction")
}

// ProvideChargingProfiles returns [control.ErrNotSupported].
func (*Target) ProvideChargingProfiles(context.Context, string, bool) error {
	return notInCitrineOS("a switch for charging profiles")
}

// Pay returns [control.ErrNotSupported].
func (*Target) Pay(context.Context, string, json.RawMessage) error {
	return notInCitrineOS("a payment terminal")
}

// ScanQRCode returns [control.ErrNotSupported].
func (*Target) ScanQRCode(context.Context, string, control.QRCode) error {
	return notInCitrineOS("a test payment behind a QR code")
}

func notInCitrineOS(what string) error {
	return fmt.Errorf("%w: CitrineOS has no API for %s",
		control.ErrNotSupported, what)
}

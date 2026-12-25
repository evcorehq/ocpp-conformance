//go:build !unit && !integration

package citrineos_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/evcorehq/ocpp-conformance/control"
)

// CitrineOS has no API for the operator steps of OCPP 2.1.
func TestOperationsWithoutAnAPI(t *testing.T) {
	t.Parallel()

	target := closedTarget(t)
	ctx := t.Context()
	body := json.RawMessage(emptyObject)
	token := tokenInfo(statusAccepted, "")
	token.Type = "Central"
	token.Account = body

	for name, err := range map[string]error{
		"limit":    target.LimitTransaction(ctx, stationID, body),
		"profiles": target.ProvideChargingProfiles(ctx, stationID, true),
		"pay":      target.Pay(ctx, stationID, body),
		"scan": target.ScanQRCode(ctx, stationID, control.QRCode{
			EVSEID: oneRequest, Fault: "", MaxEnergy: "", MaxCost: "",
			MaxTime: notSet,
		}),
		"account": target.ProvisionIDToken(ctx, childTag, token),
	} {
		if !errors.Is(err, control.ErrNotSupported) {
			t.Errorf("%s: error = %v, want ErrNotSupported", name, err)
		}
	}
}

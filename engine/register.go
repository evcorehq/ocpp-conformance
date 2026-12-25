package engine

import (
	"context"
	"fmt"

	"github.com/evcorehq/ocpp-conformance/control"
	"github.com/evcorehq/ocppapi/admin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// maxSecurityProfile is the highest security profile that the rig sets up.
// Profile 3 needs a client certificate for the station.
const maxSecurityProfile = 2

// RegisterStation makes the station known to the engine with the
// Administration API: CreateStation, and for a station that exists,
// SetAuthorizationKey when the request sets a password, then
// SetSecurityProfile. The engine uses the new values from the station's
// next connection on. Security profile 3 gets [control.ErrNotSupported].
func (t *Target) RegisterStation(
	ctx context.Context,
	stationID string,
	station control.Station,
) error {
	if station.SecurityProfile > maxSecurityProfile {
		return fmt.Errorf("%w: security profile %d",
			control.ErrNotSupported, station.SecurityProfile)
	}

	profile := int32(station.SecurityProfile) //nolint:gosec // 0 to 2

	_, err := t.admin.CreateStation(ctx, &admin.CreateStationRequest{
		StationId:        stationID,
		SecurityProfile:  profile,
		AuthorizationKey: station.BasicAuthPassword,
	})
	if status.Code(err) != codes.AlreadyExists {
		return administrationError("create station", err)
	}

	if station.BasicAuthPassword != nil {
		_, err = t.admin.SetAuthorizationKey(ctx,
			&admin.SetAuthorizationKeyRequest{
				StationId:        stationID,
				AuthorizationKey: station.BasicAuthPassword,
			})
		if err != nil {
			return administrationError("set password", err)
		}
	}

	_, err = t.admin.SetSecurityProfile(ctx, &admin.SetSecurityProfileRequest{
		StationId:       stationID,
		SecurityProfile: profile,
	})

	return administrationError("set security profile", err)
}

// administrationError maps an error of the Administration API to the
// control errors. It returns nil for nil.
func administrationError(operation string, err error) error {
	if err == nil {
		return nil
	}

	code := status.Code(err)
	if code == codes.Unavailable || code == codes.DeadlineExceeded {
		return fmt.Errorf("%w: %s: %w",
			control.ErrCSMSUnavailable, operation, err)
	}

	return fmt.Errorf("%w: %s: %w", control.ErrCSMSRefused, operation, err)
}

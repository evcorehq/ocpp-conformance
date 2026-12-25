package engine

import (
	"context"
	"fmt"
	"slices"

	"github.com/evcorehq/ocpp-conformance/control"
	"github.com/evcorehq/ocppapi/admin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// RegisterStation makes the station known to the engine with the
// Administration API: CreateStation, and for a station that exists,
// SetAuthorizationKey when the request sets a password, SetCertificateSubject
// when it names a client certificate, then SetSecurityProfile. The engine uses
// the new values from the station's next connection on.
func (t *Target) RegisterStation(
	ctx context.Context,
	stationID string,
	station control.Station,
) error {
	profile := int32(station.SecurityProfile) //nolint:gosec // 0 to 3
	subject := certificateSubject(station)

	key := passwordOf(station, control.Version16)
	password := passwordOf(station, control.Version201, control.Version21)

	_, err := t.admin.CreateStation(ctx, &admin.CreateStationRequest{
		StationId:          stationID,
		SecurityProfile:    profile,
		AuthorizationKey:   key,
		CertificateSubject: subject,
		BasicAuthPassword:  password,
	})
	if status.Code(err) != codes.AlreadyExists {
		return administrationError("create station", err)
	}

	if station.BasicAuthPassword != nil {
		_, err = t.admin.SetAuthorizationKey(ctx,
			&admin.SetAuthorizationKeyRequest{
				StationId:         stationID,
				AuthorizationKey:  key,
				BasicAuthPassword: password,
			})
		if err != nil {
			return administrationError("set password", err)
		}
	}

	if subject != nil {
		_, err = t.admin.SetCertificateSubject(ctx,
			&admin.SetCertificateSubjectRequest{
				StationId: stationID, CertificateSubject: subject,
			})
		if err != nil {
			return administrationError("set certificate subject", err)
		}
	}

	_, err = t.admin.SetSecurityProfile(ctx, &admin.SetSecurityProfileRequest{
		StationId:       stationID,
		SecurityProfile: profile,
	})

	return administrationError("set security profile", err)
}

// passwordOf returns the password of the station when it speaks one of
// versions, and nil otherwise: OCPP 1.6 and OCPP 2.x have different fields for
// it.
func passwordOf(station control.Station, versions ...string) *string {
	if !slices.Contains(versions, station.OCPPVersion) {
		return nil
	}

	return station.BasicAuthPassword
}

// certificateSubject returns what the certificate of the station must name,
// or nil when the request names no certificate.
func certificateSubject(station control.Station) *admin.CertificateSubject {
	if station.SerialNumber == "" && station.OrganizationName == "" {
		return nil
	}

	return &admin.CertificateSubject{
		SerialNumber:     station.SerialNumber,
		OrganizationName: station.OrganizationName,
	}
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

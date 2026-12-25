//go:build !unit && !integration

package engine_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/evcorehq/ocpp-conformance/control"
	"github.com/evcorehq/ocpp-conformance/engine"
	"github.com/evcorehq/ocppapi/admin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	stationPassword = "00112233445566778899aabbccddeeff"

	callCreate   = "create"
	callPassword = "password"
	callProfile  = "profile"
	callSubject  = "subject"

	serialNumber = "SN-0001"
	organization = "Example CPO"

	createdPlain = "create CP01 0 "

	profileNone        = 0
	profileBasicAuth   = 1
	profileTLS         = 2
	profileCertificate = 3
)

// errStationExists is the answer to CreateStation for a known station.
var errStationExists = status.Error(codes.AlreadyExists, "exists")

// administration records the calls to the Administration API and answers
// each method with its error of errs.
type administration struct {
	admin.AdministrationServiceClient

	errs  map[string]error
	calls []string
}

func newAdministration(errs map[string]error) *administration {
	return &administration{
		AdministrationServiceClient: nil, errs: errs, calls: nil,
	}
}

// textPassword returns the OCPP 2.x password of a request, marked as text.
func textPassword(req interface{ GetBasicAuthPassword() string }) string {
	password := req.GetBasicAuthPassword()
	if password == "" {
		return ""
	}

	return "text " + password
}

func (a *administration) CreateStation(
	_ context.Context, req *admin.CreateStationRequest, _ ...grpc.CallOption,
) (*admin.CreateStationResponse, error) {
	a.calls = append(a.calls, fmt.Sprintf("%s %s %d %s%s%s", callCreate,
		req.GetStationId(), req.GetSecurityProfile(),
		req.GetAuthorizationKey(), textPassword(req),
		req.GetCertificateSubject().GetSerialNumber()))

	return new(admin.CreateStationResponse), a.errs[callCreate]
}

func (a *administration) SetSecurityProfile(
	_ context.Context,
	req *admin.SetSecurityProfileRequest,
	_ ...grpc.CallOption,
) (*admin.SetSecurityProfileResponse, error) {
	a.calls = append(a.calls, fmt.Sprintf("%s %s %d", callProfile,
		req.GetStationId(), req.GetSecurityProfile()))

	return new(admin.SetSecurityProfileResponse), a.errs[callProfile]
}

func (a *administration) SetAuthorizationKey(
	_ context.Context,
	req *admin.SetAuthorizationKeyRequest,
	_ ...grpc.CallOption,
) (*admin.SetAuthorizationKeyResponse, error) {
	a.calls = append(a.calls, fmt.Sprintf("%s %s %s%s", callPassword,
		req.GetStationId(), req.GetAuthorizationKey(), textPassword(req)))

	return new(admin.SetAuthorizationKeyResponse), a.errs[callPassword]
}

func (a *administration) SetCertificateSubject(
	_ context.Context,
	req *admin.SetCertificateSubjectRequest,
	_ ...grpc.CallOption,
) (*admin.SetCertificateSubjectResponse, error) {
	subject := req.GetCertificateSubject()
	a.calls = append(a.calls, fmt.Sprintf("%s %s %s of %s", callSubject,
		req.GetStationId(), subject.GetSerialNumber(),
		subject.GetOrganizationName()))

	return new(admin.SetCertificateSubjectResponse), a.errs[callSubject]
}

func registerWith(
	t *testing.T, api *administration, registration control.Station,
) error {
	t.Helper()

	target, err := engine.New(engine.Config{
		WebPaymentSecret: "",
		HTTPClient:       http.DefaultClient, CommandDone: nil,
		Administration:   api,
		ReferenceCSMSURL: "http://reference-csms:8081",
		CommandWait:      engine.DefaultCommandWait,
	})
	if err != nil {
		t.Fatal(err)
	}

	//nolint:wrapcheck // the tests check the error as it is
	return target.RegisterStation(t.Context(), stationID, registration)
}

// station returns the registration of a station with profile and, unless it
// is empty, password.
func station(profile int, password string) control.Station {
	if password == "" {
		return control.Station{
			OCPPVersion:     control.Version16,
			SecurityProfile: profile, BasicAuthPassword: nil,
			SerialNumber: "", OrganizationName: "",
		}
	}

	return control.Station{
		OCPPVersion:     control.Version16,
		SecurityProfile: profile, BasicAuthPassword: &password,
		SerialNumber: "", OrganizationName: "",
	}
}

// certified returns the registration of a station with a client certificate.
func certified() control.Station {
	return control.Station{
		OCPPVersion:     control.Version16,
		SecurityProfile: profileCertificate, BasicAuthPassword: nil,
		SerialNumber: serialNumber, OrganizationName: organization,
	}
}

// checkCalls registers station and checks the calls to the Administration
// API, which answers with errs.
func checkCalls(
	t *testing.T,
	errs map[string]error,
	registration control.Station,
	want ...string,
) {
	t.Helper()

	api := newAdministration(errs)

	err := registerWith(t, api, registration)
	if err != nil {
		t.Fatal(err)
	}

	if !slices.Equal(api.calls, want) {
		t.Errorf("calls = %q, want %q", api.calls, want)
	}
}

func TestRegisterNewStation(t *testing.T) {
	t.Parallel()

	checkCalls(t, nil, station(profileNone, ""), createdPlain)
	checkCalls(t, nil, station(profileBasicAuth, stationPassword),
		"create CP01 1 "+stationPassword)
}

func TestRegisterKnownStation(t *testing.T) {
	t.Parallel()

	exists := map[string]error{
		callCreate: errStationExists,
	}

	checkCalls(t, exists, station(profileNone, ""),
		createdPlain, "profile CP01 0")
	checkCalls(t, exists, station(profileTLS, stationPassword),
		"create CP01 2 "+stationPassword,
		"password CP01 "+stationPassword,
		"profile CP01 2")
}

// The password of an OCPP 2.x station is a text.
func TestRegisterStation2(t *testing.T) {
	t.Parallel()

	for _, version := range []string{control.Version201, control.Version21} {
		registration := station(profileBasicAuth, stationPassword)
		registration.OCPPVersion = version

		checkCalls(t, map[string]error{callCreate: errStationExists},
			registration,
			"create CP01 1 text "+stationPassword,
			"password CP01 text "+stationPassword,
			"profile CP01 1")
	}
}

func TestRegisterStationErrors(t *testing.T) {
	t.Parallel()

	exists := errStationExists
	refused := status.Error(codes.InvalidArgument, "refused")

	for name, test := range map[string]struct {
		errs map[string]error
		want error
	}{
		"unavailable": {
			errs: map[string]error{
				callCreate: status.Error(codes.Unavailable, "down"),
			},
			want: control.ErrCSMSUnavailable,
		},
		"late": {
			errs: map[string]error{
				callCreate: status.Error(codes.DeadlineExceeded, "late"),
			},
			want: control.ErrCSMSUnavailable,
		},
		"create refused": {
			errs: map[string]error{callCreate: refused},
			want: control.ErrCSMSRefused,
		},
		"password refused": {
			errs: map[string]error{callCreate: exists, callPassword: refused},
			want: control.ErrCSMSRefused,
		},
		"subject refused": {
			errs: map[string]error{callCreate: exists, callSubject: refused},
			want: control.ErrCSMSRefused,
		},
		"profile refused": {
			errs: map[string]error{callCreate: exists, callProfile: refused},
			want: control.ErrCSMSRefused,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			registration := station(profileBasicAuth, stationPassword)
			registration.SerialNumber = serialNumber

			err := registerWith(
				t, newAdministration(test.errs), registration,
			)
			if !errors.Is(err, test.want) {
				t.Errorf(errFmt, err, test.want)
			}
		})
	}
}

func TestRegisterStationClientCertificate(t *testing.T) {
	t.Parallel()

	exists := map[string]error{
		callCreate: errStationExists,
	}

	checkCalls(t, nil, certified(), "create CP01 3 "+serialNumber)
	checkCalls(t, exists, certified(),
		"create CP01 3 "+serialNumber,
		"subject CP01 "+serialNumber+" of "+organization,
		"profile CP01 3")
}

func TestNewNeedsTheAdministrationAPI(t *testing.T) {
	t.Parallel()

	_, err := engine.New(engine.Config{
		WebPaymentSecret: "",
		HTTPClient:       nil, CommandDone: nil, Administration: nil,
		ReferenceCSMSURL: "http://reference-csms:8081",
		CommandWait:      engine.DefaultCommandWait,
	})
	if !errors.Is(err, engine.ErrConfig) {
		t.Errorf(errFmt, err, engine.ErrConfig)
	}
}

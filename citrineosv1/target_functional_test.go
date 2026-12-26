//go:build !unit && !integration

package citrineosv1_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/evcorehq/ocpp-conformance/citrineosv1"
	"github.com/evcorehq/ocpp16types"
	"github.com/evcorehq/octane-adapters/control"
)

const (
	stationID   = "CP01"
	idToken     = "04A1B2C3"
	schemaPath  = "/v2/query"
	interval    = 60
	lastRequest = 1
	// certificateProfile is security profile 3.
	certificateProfile = 3
	confirmed          = `{"success":true}`
	action             = "Reset"
)

// fakeCitrine stands in for CitrineOS and Hasura. It confirms every request
// until a test sets another answer.
type fakeCitrine struct {
	answer   string
	requests []string
	status   int
	mu       sync.Mutex
}

func (f *fakeCitrine) ServeHTTP(writer http.ResponseWriter, req *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()

	body, _ := io.ReadAll(req.Body)
	f.requests = append(f.requests,
		req.Method+" "+req.URL.RequestURI()+" "+string(body))

	writer.WriteHeader(f.status)
	_, _ = io.WriteString(writer, f.answer)
}

// set makes the fake give another answer.
func (f *fakeCitrine) set(status int, answer string) {
	f.mu.Lock()
	defer f.mu.Unlock()

	f.status, f.answer = status, answer
}

// all returns the requests so far, one on each line.
func (f *fakeCitrine) all() string {
	f.mu.Lock()
	defer f.mu.Unlock()

	return strings.Join(f.requests, "\n")
}

// last returns the last request.
func (f *fakeCitrine) last() string {
	f.mu.Lock()
	defer f.mu.Unlock()

	return f.requests[len(f.requests)-lastRequest]
}

func start(t *testing.T) (*citrineosv1.Target, *fakeCitrine) {
	t.Helper()

	fake := &fakeCitrine{
		answer: confirmed, requests: nil,
		status: http.StatusOK, mu: sync.Mutex{},
	}
	srv := httptest.NewServer(fake)
	t.Cleanup(srv.Close)

	return citrineosv1.New(citrineosv1.Config{
		HTTPClient: srv.Client(), APIURL: srv.URL,
		SchemaURL: srv.URL + schemaPath,
	}), fake
}

func station(version string) control.Station {
	password := "station-password"

	return control.Station{
		OCPPVersion:     version,
		SecurityProfile: certificateProfile, BasicAuthPassword: &password,
		SerialNumber: "", OrganizationName: "Example CPO",
	}
}

func token(t *testing.T) control.IDToken {
	t.Helper()

	expiry, err := ocpp16types.NewDateTime(
		time.Now().Add(time.Hour).UTC().Format(time.RFC3339))
	if err != nil {
		t.Fatal(err)
	}

	return control.IDToken{ //nolint:exhaustruct_v5 // no account
		Status: "Accepted", ExpiryDate: &expiry,
		Type: "ISO14443", GroupID: "GROUP",
	}
}

// operation is one operator step, and what its last request holds.
type operation struct {
	call func() error
	want []string
}

func operations(
	t *testing.T, target *citrineosv1.Target,
) map[string]operation {
	t.Helper()

	seconds := interval

	return map[string]operation{
		"register": {func() error {
			return target.RegisterStation(
				t.Context(), stationID, station(control.Version201))
		}, []string{
			"POST /data/configuration/password ",
			`"password":"station-password"`,
		}},
		"boot": {func() error {
			return target.SetBootNotification(t.Context(), stationID,
				control.BootNotification{
					Status:   ocpp16types.RegistrationStatusPending,
					Interval: &seconds,
				})
		}, []string{
			"PUT /data/configuration/boot?stationId=CP01 ",
			`"bootRetryInterval":60`, `"status":"Pending"`,
			`"getBaseReportOnPending":false`,
		}},
		"token": {func() error {
			return target.ProvisionIDToken(t.Context(), idToken, token(t))
		}, []string{
			"PUT /data/evdriver/authorization?idToken=04A1B2C3&type=ISO14443 ",
			`"groupIdToken":{"idToken":"GROUP","type":"ISO14443"}`,
			"cacheExpiryDateTime",
		}},
		"command": {func() error {
			return target.SendCommand(t.Context(), stationID, action,
				json.RawMessage(`{"type":"Immediate"}`))
		}, []string{
			"POST /ocpp/configuration/reset?identifier=CP01&tenantId=1 ",
			`{"type":"Immediate"}`,
		}},
	}
}

func TestTarget(t *testing.T) {
	t.Parallel()

	target, fake := start(t)

	for name, step := range operations(t, target) {
		t.Log(name)
		check(t, fake, step)
	}
}

// check runs the step, compares its last request, and runs it again with a
// CitrineOS that refuses it.
func check(t *testing.T, fake *fakeCitrine, step operation) {
	t.Helper()

	fake.set(http.StatusOK, confirmed)

	err := step.call()
	if err != nil {
		t.Error(err)
	}

	for _, want := range step.want {
		if !strings.Contains(fake.last(), want) {
			t.Errorf("request = %s, want %s", fake.last(), want)
		}
	}

	fake.set(http.StatusBadRequest, "wrong")

	err = step.call()
	if !errors.Is(err, control.ErrCSMSRefused) {
		t.Errorf("error = %v, want ErrCSMSRefused", err)
	}
}

func TestRegisterStationWritesTheDatabase(t *testing.T) {
	t.Parallel()

	target, fake := start(t)

	err := target.RegisterStation(
		t.Context(), "CP'01", station(control.Version201))
	if err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{
		"POST /v2/query ", `VALUES ('CP''01', false`,
		`"stationId\" = 'CP''01'`,
		"PUT /data/monitoring/variableAttribute?setOnCharger=true&",
		`"value":"Example CPO"`,
	} {
		if !strings.Contains(fake.all(), want) {
			t.Errorf("requests = %s, want %s", fake.all(), want)
		}
	}
}

func TestRegisterStationWithoutPassword(t *testing.T) {
	t.Parallel()

	target, fake := start(t)
	plain := control.Station{ //nolint:exhaustruct_v5 // only the version
		OCPPVersion: control.Version201,
	}

	err := target.RegisterStation(t.Context(), stationID, plain)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.HasPrefix(fake.all(), "POST "+schemaPath) ||
		strings.Contains(fake.all(), "\n") {
		t.Errorf("requests = %s, want only the station", fake.all())
	}
}

func TestSendCommandNotConfirmed(t *testing.T) {
	t.Parallel()

	target, fake := start(t)
	fake.set(http.StatusOK, `{"success":false}`)

	err := target.SendCommand(t.Context(), stationID, action, nil)
	if !errors.Is(err, control.ErrCSMSRefused) {
		t.Errorf("error = %v, want ErrCSMSRefused", err)
	}
}

func TestSendCommandUnavailable(t *testing.T) {
	t.Parallel()

	target := citrineosv1.New(citrineosv1.Config{
		HTTPClient: http.DefaultClient,
		APIURL:     "http://127.0.0.1:1", SchemaURL: "",
	})

	err := target.SendCommand(t.Context(), stationID, action, nil)
	if !errors.Is(err, control.ErrCSMSUnavailable) {
		t.Errorf("error = %v, want ErrCSMSUnavailable", err)
	}
}

func TestNotSupported(t *testing.T) {
	t.Parallel()

	target, _ := start(t)
	withAccount := token(t)
	withAccount.Account = json.RawMessage(`{}`)

	for name, err := range map[string]error{
		"version": target.RegisterStation(
			t.Context(), stationID, station(control.Version16)),
		"account": target.ProvisionIDToken(t.Context(), idToken, withAccount),
		"command": target.SendCommand(
			t.Context(), stationID, "SetDefaultTariff", nil),
	} {
		if !errors.Is(err, control.ErrNotSupported) {
			t.Errorf("%s: error = %v, want ErrNotSupported", name, err)
		}
	}
}

// Each action of OCPP 2.0.1 that a CSMS sends has an endpoint.
func TestSendCommandModules(t *testing.T) {
	t.Parallel()

	target, fake := start(t)

	for command, module := range map[string]string{
		"CertificateSigned":      "certificates",
		"RequestStopTransaction": "evdriver",
		"SetVariables":           "monitoring",
		"GetLog":                 "reporting",
		"SetChargingProfile":     "smartcharging",
		"CostUpdated":            "transactions",
	} {
		err := target.SendCommand(t.Context(), stationID, command, nil)
		if err != nil || !strings.Contains(fake.last(), "/ocpp/"+module+"/") {
			t.Errorf("%s: %v, request = %s, want module %s",
				command, err, fake.last(), module)
		}
	}
}

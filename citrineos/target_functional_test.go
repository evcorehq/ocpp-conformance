//go:build !unit && !integration

package citrineos_test

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/ocpp-conformance/citrineos"
	"github.com/evcorehq/ocpp-conformance/control"
	"github.com/evcorehq/ocpp16types"
)

const (
	statusAccepted     = "Accepted"
	profileNone        = 0
	profileBasicAuth   = 1
	profileCertificate = 3
	passwordText       = "station-password"
	stationID          = "CP01"
	adminSecret        = "s3cret"
	tenantID           = 1
	bootInterval       = 300
	wantTokens         = 2
	wantRequests       = 3
	wantAuths          = 2
	actionReset        = "Reset"
	payloadReset       = `{"type":"Hard"}`
	childTag           = "CHILD"
	parentTag          = "PARENT"
	refusedFmt         = "%s: error = %v, want ErrCSMSRefused"
	unavailableFmt     = "%s: error = %v, want ErrCSMSUnavailable"
	requestFmt         = "request = %s %v"
	emptyObject        = `{}`
	successBody        = `[{"success":true}]`
	fieldStatus        = "status"
	exchangeBoot       = 1
	oneRequest         = 1
)

// fixedNow is 2026-12-20T17:00:00Z.
func fixedNow() time.Time {
	const unixSeconds = 1797786000

	return time.Unix(unixSeconds, notSet).UTC()
}

func newTarget(t *testing.T, fake *fakeCitrine) *citrineos.Target {
	t.Helper()

	srv := httptest.NewServer(fake)
	t.Cleanup(srv.Close)

	target, err := citrineos.New(citrineos.Config{
		HTTPClient:         srv.Client(),
		Now:                fixedNow,
		APIURL:             srv.URL,
		GraphQLURL:         srv.URL + pathGraphQL,
		GraphQLAdminSecret: adminSecret,
		TenantID:           tenantID,
	})
	if err != nil {
		t.Fatal(err)
	}

	return target
}

// closedTarget returns a Target whose CitrineOS cannot be reached.
func closedTarget(t *testing.T) *citrineos.Target {
	t.Helper()

	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()

	return plainTarget(t, srv.URL)
}

func plainTarget(t *testing.T, base string) *citrineos.Target {
	t.Helper()

	target, err := citrineos.New(citrineos.Config{
		HTTPClient:         nil,
		Now:                nil,
		APIURL:             base,
		GraphQLURL:         base + pathGraphQL,
		GraphQLAdminSecret: "",
		TenantID:           tenantID,
	})
	if err != nil {
		t.Fatal(err)
	}

	return target
}

// registration returns a station with a security profile and a password.
func registration(profile int, password *string) control.Station {
	return control.Station{
		OCPPVersion:     control.Version16,
		SecurityProfile: profile, BasicAuthPassword: password,
		SerialNumber: "", OrganizationName: "",
	}
}

func noPassword() control.Station {
	return registration(profileNone, nil)
}

func accepted() control.BootNotification {
	return control.BootNotification{
		Status:   ocpp16types.RegistrationStatusAccepted,
		Interval: nil,
	}
}

func tokenInfo(status, group string) control.IDToken {
	return control.IDToken{
		Status: status, ExpiryDate: nil, Type: "", GroupID: group, Account: nil,
	}
}

func TestNew(t *testing.T) {
	t.Parallel()

	bad := []citrineos.Config{
		{nil, nil, "", "http://g/v1/graphql", "", tenantID},
		{nil, nil, "http://c:8080", "graphql", "", tenantID},
		{nil, nil, "http://c:8080", "http://g/v1/graphql", "", notSet},
	}
	for _, cfg := range bad {
		_, err := citrineos.New(cfg)
		if !errors.Is(err, citrineos.ErrConfig) {
			t.Errorf("New(%+v) error = %v, want ErrConfig", cfg, err)
		}
	}
}

func TestRegisterStation(t *testing.T) {
	t.Parallel()

	fake := newFake()
	target := newTarget(t, fake)

	for range wantTokens {
		err := target.RegisterStation(t.Context(), stationID, noPassword())
		if err != nil {
			t.Fatal(err)
		}
	}

	// read, insert, read: the second call inserts nothing.
	if len(fake.stations) != tenantID || len(fake.exchanges) != wantRequests {
		t.Fatalf("stations = %v, requests = %d; want one station, 3 calls",
			fake.stations, len(fake.exchanges))
	}

	checkStationInsert(t, fake.exchanges[exchangeBoot])
}

// registration201 returns the registration of an OCPP 2.0.1 station.
func registration201(profile int, password *string) control.Station {
	return versioned(control.Version201, profile, password)
}

// versioned returns the registration of a station that speaks version.
func versioned(version string, profile int, password *string) control.Station {
	station := registration(profile, password)
	station.OCPPVersion = version

	return station
}

// A station that comes back with another OCPP version keeps its row, and its
// commands go to the endpoints of that version.
func TestStationChangesVersion(t *testing.T) {
	t.Parallel()

	fake := newFake()
	fake.restBody = successBody
	target := newTarget(t, fake)

	for _, station := range []control.Station{
		noPassword(), registration201(profileNone, nil),
	} {
		err := target.RegisterStation(t.Context(), stationID, station)
		if err != nil {
			t.Fatal(err)
		}
	}

	if got := fake.last().object()["protocol"]; got != "ocpp2.0.1" {
		t.Errorf("protocol = %v, want ocpp2.0.1", got)
	}

	err := target.SendCommand(t.Context(), stationID, "GetBaseReport",
		json.RawMessage(emptyObject))
	if err != nil {
		t.Fatal(err)
	}

	const want = "POST /ocpp/2.0.1/reporting/getBaseReport" +
		"?identifier=CP01&tenantId=1"
	if got := fake.last().line; got != want {
		t.Errorf("request = %s, want %s", got, want)
	}
}

// The password of an OCPP 2.0.1 station goes to CitrineOS as it is.
func TestRegisterStationPassword201(t *testing.T) {
	t.Parallel()

	fake := newFake()
	fake.restBody = `{"success":true}`
	password := passwordText

	err := newTarget(t, fake).RegisterStation(t.Context(), stationID,
		registration201(profileBasicAuth, &password))
	if err != nil {
		t.Fatal(err)
	}

	if got := fake.last().body["password"]; got != passwordText {
		t.Errorf("password = %v, want %s", got, passwordText)
	}
}

func checkStationInsert(t *testing.T, insert exchange) {
	t.Helper()

	object := insert.object()
	if object["protocol"] != "ocpp1.6" ||
		object["tenantId"] != float64(tenantID) ||
		object["createdAt"] != "2026-12-20T17:00:00Z" {
		t.Fatalf("object = %v", object)
	}

	if insert.header.Get("X-Hasura-Admin-Secret") != adminSecret {
		t.Fatal("admin secret header missing")
	}
}

func TestSetBootNotification(t *testing.T) {
	t.Parallel()

	fake := newFake()
	target := newTarget(t, fake)
	interval := bootInterval
	answer := control.BootNotification{
		Status:   ocpp16types.RegistrationStatusPending,
		Interval: &interval,
	}

	err := target.SetBootNotification(t.Context(), stationID, answer)
	if err != nil {
		t.Fatal(err)
	}

	got := fake.last()
	if got.line != "PUT /commands/bootConfig?ocppConnectionName=CP01"+
		"&tenantId=1" || got.body[fieldStatus] != "Pending" ||
		got.body["heartbeatInterval"] != float64(bootInterval) {
		t.Fatalf(requestFmt, got.line, got.body)
	}

	if got.header.Get("Authorization") != "Bearer tok1" {
		t.Fatalf("Authorization = %q", got.header.Get("Authorization"))
	}

	err = target.SetBootNotification(t.Context(), stationID, accepted())
	if err != nil {
		t.Fatal(err)
	}

	_, hasInterval := fake.last().body["heartbeatInterval"]
	if hasInterval || fake.tokens != tenantID {
		t.Fatalf("body = %v, tokens = %d; want no interval, cached token",
			fake.last().body, fake.tokens)
	}
}

// A station that waits tries again after the same interval.
func TestSetBootNotificationPending(t *testing.T) {
	t.Parallel()

	fake := newFake()
	interval := bootInterval

	err := newTarget(t, fake).SetBootNotification(t.Context(), stationID,
		control.BootNotification{
			Status:   ocpp16types.RegistrationStatusPending,
			Interval: &interval,
		})
	if err != nil {
		t.Fatal(err)
	}

	body := fake.last().body
	if body["bootRetryInterval"] != float64(bootInterval) {
		t.Fatalf("body = %v, want the retry interval", body)
	}
}

func TestSetBootNotificationErrors(t *testing.T) {
	t.Parallel()

	tests := map[int]error{
		http.StatusNotFound:            control.ErrUnknownStation,
		http.StatusInternalServerError: control.ErrCSMSRefused,
	}

	for status, want := range tests {
		fake := newFake()
		fake.restStatus = status
		target := newTarget(t, fake)

		err := target.SetBootNotification(t.Context(), stationID, accepted())
		if !errors.Is(err, want) {
			t.Errorf("HTTP %d: error = %v, want %v", status, err, want)
		}
	}

	err := closedTarget(t).SetBootNotification(
		t.Context(), stationID, accepted())
	if !errors.Is(err, control.ErrCSMSUnavailable) {
		t.Errorf(unavailableFmt, "unreachable", err)
	}
}

func TestTokenRenewedOn401(t *testing.T) {
	t.Parallel()

	fake := newFake()
	fake.reject = true
	target := newTarget(t, fake)

	err := target.SetBootNotification(t.Context(), stationID, accepted())
	if err != nil {
		t.Fatal(err)
	}

	if fake.tokens != wantTokens {
		t.Fatalf("tokens = %d, want 2", fake.tokens)
	}
}

func TestTokenRefused(t *testing.T) {
	t.Parallel()

	answers := map[string]http.HandlerFunc{
		"forbidden": func(writer http.ResponseWriter, _ *http.Request) {
			writer.WriteHeader(http.StatusForbidden)
		},
		"empty": func(writer http.ResponseWriter, _ *http.Request) {
			_, _ = writer.Write([]byte(emptyObject))
		},
	}

	for name, answer := range answers {
		srv := httptest.NewServer(answer)
		t.Cleanup(srv.Close)

		err := plainTarget(t, srv.URL).SendCommand(t.Context(), stationID,
			actionReset, json.RawMessage(payloadReset))
		if !errors.Is(err, control.ErrCSMSRefused) {
			t.Errorf(refusedFmt, name, err)
		}
	}
}

func TestProvisionIDToken(t *testing.T) {
	t.Parallel()

	fake := newFake()
	target := newTarget(t, fake)

	err := target.ProvisionIDToken(t.Context(), parentTag,
		tokenInfo(statusAccepted, ""))
	if err != nil {
		t.Fatal(err)
	}

	expiry, err := ocpp16types.NewDateTime("2030-01-02T03:04:05Z")
	if err != nil {
		t.Fatal(err)
	}

	info := tokenInfo("Expired", parentTag)
	info.ExpiryDate = &expiry

	err = target.ProvisionIDToken(t.Context(), childTag, info)
	if err != nil {
		t.Fatal(err)
	}

	checkInsert(t, fake.last().object())

	// Provisioning again updates the row.
	err = target.ProvisionIDToken(t.Context(), childTag,
		tokenInfo("Blocked", ""))
	if err != nil {
		t.Fatal(err)
	}

	query := fake.last().query()
	if !strings.Contains(query, "update_Authorizations_by_pk") ||
		len(fake.auths) != wantAuths {
		t.Fatalf("query = %q, auths = %v; want an update, 2 rows",
			query, fake.auths)
	}
}

func checkInsert(t *testing.T, insert map[string]any) {
	t.Helper()

	if insert[varIDToken] != childTag || insert[fieldStatus] != "Expired" ||
		insert["groupAuthorizationId"] != float64(firstRowID) {
		t.Fatalf("insert = %v, want CHILD Expired with parent 1", insert)
	}

	if insert["idTokenType"] != "Central" ||
		insert["isPrepaid"] != any(false) ||
		insert["cacheExpiryDateTime"] != "2030-01-02T03:04:05Z" {
		t.Fatalf("insert = %v, want Central, not prepaid, expiry", insert)
	}
}

func TestProvisionTypedIDToken(t *testing.T) {
	t.Parallel()

	fake := newFake()
	token := tokenInfo(statusAccepted, "")
	token.Type = "ISO14443"

	err := newTarget(t, fake).ProvisionIDToken(t.Context(), childTag, token)
	if err != nil {
		t.Fatal(err)
	}

	if got := fake.last().object()["idTokenType"]; got != token.Type {
		t.Fatalf("idTokenType = %v, want %s", got, token.Type)
	}
}

func TestProvisionIDTokenUnknownParent(t *testing.T) {
	t.Parallel()

	target := newTarget(t, newFake())

	err := target.ProvisionIDToken(t.Context(), childTag,
		tokenInfo(statusAccepted, parentTag))
	if !errors.Is(err, control.ErrCSMSRefused) {
		t.Fatalf(refusedFmt, "unknown parent", err)
	}
}

func graphQLFailures() map[string]func(*fakeCitrine) {
	return map[string]func(*fakeCitrine){
		"http": func(fake *fakeCitrine) {
			fake.gqlStatus = http.StatusInternalServerError
		},
		"errors": func(fake *fakeCitrine) {
			fake.graphQL = func(graphQLRequest) string {
				return `{"errors":[{"message":"no"}]}`
			}
		},
		"data": func(fake *fakeCitrine) {
			fake.graphQL = func(graphQLRequest) string {
				return `{"data":[1]}`
			}
		},
	}
}

func TestGraphQLErrors(t *testing.T) {
	t.Parallel()

	for name, set := range graphQLFailures() {
		fake := newFake()
		set(fake)
		target := newTarget(t, fake)

		errs := []error{
			target.RegisterStation(t.Context(), stationID, noPassword()),
			target.ProvisionIDToken(t.Context(), childTag,
				tokenInfo(statusAccepted, "")),
			target.ProvisionIDToken(t.Context(), childTag,
				tokenInfo(statusAccepted, parentTag)),
		}

		for _, err := range errs {
			if !errors.Is(err, control.ErrCSMSRefused) {
				t.Errorf(refusedFmt, name, err)
			}
		}
	}
}

func TestSendCommand(t *testing.T) {
	t.Parallel()

	fake := newFake()
	fake.restBody = successBody
	target := newTarget(t, fake)

	err := target.SendCommand(t.Context(), stationID,
		"RemoteStartTransaction", json.RawMessage(`{"idTag":"AABBCC"}`))
	if err != nil {
		t.Fatal(err)
	}

	got := fake.last()
	if got.line != "POST /ocpp/1.6/evdriver/remoteStartTransaction"+
		"?identifier=CP01&tenantId=1" || got.body["idTag"] != "AABBCC" {
		t.Fatalf(requestFmt, got.line, got.body)
	}
}

type commandCase struct {
	want    error
	name    string
	action  string
	body    string
	payload string
	status  int
}

func commandCases() []commandCase {
	return []commandCase{
		{
			control.ErrNotSupported, "no endpoint", "ReserveNow", "",
			payloadReset, notSet,
		},
		{
			control.ErrCSMSRefused, "http", actionReset, "", payloadReset,
			http.StatusBadRequest,
		},
		{
			control.ErrCSMSRefused, "unreadable", actionReset, "{",
			payloadReset, notSet,
		},
		{
			control.ErrCSMSRefused,
			"refused",
			actionReset,
			`[{"success":false,"payload":"not connected"}]`,
			payloadReset,
			notSet,
		},
		{
			control.ErrCSMSRefused, "modules", "GetDiagnostics", "[{}]",
			payloadReset, notSet,
		},
	}
}

func TestSendCommandErrors(t *testing.T) {
	t.Parallel()

	for _, test := range commandCases() {
		fake := newFake()
		fake.restBody = test.body
		fake.restStatus = test.status
		target := newTarget(t, fake)

		err := target.SendCommand(t.Context(), stationID, test.action,
			json.RawMessage(test.payload))
		if !errors.Is(err, test.want) {
			t.Errorf("%s: error = %v, want %v", test.name, err, test.want)
		}
	}

	err := newTarget(t, newFake()).SendCommand(t.Context(), stationID,
		actionReset, json.RawMessage(`{`))
	if err == nil {
		t.Error("broken payload: error = nil, want an error")
	}
}

// moduleConfiguration is the CitrineOS module of the configuration messages.
const moduleConfiguration = "configuration"

// moduleSegment is the segment of module in the path of an endpoint.
func moduleSegment(module string) string {
	return "/" + module + "/"
}

func TestCommandModules(t *testing.T) {
	t.Parallel()

	actions := map[string]string{
		"ChangeConfiguration":  moduleConfiguration,
		"ClearCache":           "evdriver",
		"GetDiagnostics":       "reporting",
		"SetChargingProfile":   "smartcharging",
		"SignedUpdateFirmware": moduleConfiguration,
	}

	for action, module := range actions {
		fake := newFake()
		fake.restBody = successBody
		target := newTarget(t, fake)

		err := target.SendCommand(t.Context(), stationID, action,
			json.RawMessage(emptyObject))
		if err != nil ||
			!strings.Contains(fake.last().line, moduleSegment(module)) {
			t.Errorf("%s: error = %v, request = %s; want module %s",
				action, err, fake.last().line, module)
		}
	}
}

func TestCommandModules201(t *testing.T) {
	t.Parallel()

	actions := map[string]string{
		"CertificateSigned":       "certificates",
		"SetNetworkProfile":       moduleConfiguration,
		"RequestStartTransaction": "evdriver",
		"SetVariables":            "monitoring",
		"GetLog":                  "reporting",
		"GetCompositeSchedule":    "smartcharging",
		"CostUpdated":             "transactions",
	}

	fake := newFake()
	fake.restBody = successBody
	target := newTarget(t, fake)

	err := target.RegisterStation(
		t.Context(), stationID, registration201(profileNone, nil))
	if err != nil {
		t.Fatal(err)
	}

	for action, module := range actions {
		err := target.SendCommand(t.Context(), stationID, action,
			json.RawMessage(emptyObject))
		if err != nil ||
			!strings.Contains(fake.last().line, moduleSegment(module)) {
			t.Errorf("%s: error = %v, request = %s; want module %s",
				action, err, fake.last().line, module)
		}
	}

	err = target.SendCommand(t.Context(), stationID, "ChangeConfiguration",
		json.RawMessage(emptyObject))
	if !errors.Is(err, control.ErrNotSupported) {
		t.Errorf("ChangeConfiguration: error = %v, want ErrNotSupported", err)
	}
}

// CitrineOS has the endpoints of OCPP 2.0.1 for OCPP 2.1 too, and two more.
func TestCommandModules21(t *testing.T) {
	t.Parallel()

	fake := newFake()
	fake.restBody = successBody
	target := newTarget(t, fake)

	err := target.RegisterStation(t.Context(), stationID,
		versioned(control.Version21, profileNone, nil))
	if err != nil {
		t.Fatal(err)
	}

	for action, path := range map[string]string{
		"GetLog":                  "reporting/getLog",
		"SetDefaultTariff":        "transactions/setDefaultTariff",
		"NotifyWebPaymentStarted": "evdriver/notifyWebPaymentStarted",
	} {
		want := "/ocpp/2.1/" + path + "?"

		err := target.SendCommand(t.Context(), stationID, action,
			json.RawMessage(emptyObject))
		if err != nil || !strings.Contains(fake.last().line, want) {
			t.Errorf("%s: error = %v, request = %s; want %s",
				action, err, fake.last().line, want)
		}
	}

	err = target.SendCommand(t.Context(), stationID, "SetDERControl",
		json.RawMessage(emptyObject))
	if !errors.Is(err, control.ErrNotSupported) {
		t.Errorf("SetDERControl: error = %v, want ErrNotSupported", err)
	}
}

func TestUnreachable(t *testing.T) {
	t.Parallel()

	target := closedTarget(t)

	err := target.RegisterStation(t.Context(), stationID, noPassword())
	if !errors.Is(err, control.ErrCSMSUnavailable) {
		t.Errorf(unavailableFmt, "RegisterStation", err)
	}

	err = target.SendCommand(t.Context(), stationID, actionReset,
		json.RawMessage(payloadReset))
	if !errors.Is(err, control.ErrCSMSUnavailable) {
		t.Errorf(unavailableFmt, "SendCommand", err)
	}
}

func TestRegisterStationPassword(t *testing.T) {
	t.Parallel()

	fake := newFake()
	fake.restBody = `{"success":true,"payload":"Updated 1 attributes"}`
	target := newTarget(t, fake)
	password := hex.EncodeToString([]byte(passwordText))

	err := target.RegisterStation(t.Context(), stationID,
		registration(profileBasicAuth, &password))
	if err != nil {
		t.Fatal(err)
	}

	got := fake.last()
	if got.line != "POST /commands/setStationPassword?tenantId=1" ||
		got.body["password"] != passwordText ||
		got.body["setOnCharger"] != any(true) ||
		got.body["ocppConnectionName"] != stationID {
		t.Fatalf(requestFmt, got.line, got.body)
	}
}

func TestRegisterStationPasswordRefused(t *testing.T) {
	t.Parallel()

	password := hex.EncodeToString([]byte(passwordText))
	answers := map[string]int{
		`{"success":false,"payload":"Invalid password"}`: notSet,
		emptyObject: http.StatusInternalServerError,
	}

	for body, status := range answers {
		fake := newFake()
		fake.restBody = body
		fake.restStatus = status
		target := newTarget(t, fake)

		err := target.RegisterStation(t.Context(), stationID,
			registration(profileBasicAuth, &password))
		if !errors.Is(err, control.ErrCSMSRefused) {
			t.Errorf(refusedFmt, body, err)
		}
	}

	err := closedTarget(t).RegisterStation(t.Context(), stationID,
		noPassword())
	if !errors.Is(err, control.ErrCSMSUnavailable) {
		t.Errorf(unavailableFmt, "unreachable", err)
	}
}

// CitrineOS compares the commonName of a client certificate with the serial
// number of the station.
func TestRegisterStationClientCertificate(t *testing.T) {
	t.Parallel()

	fake := newFake()

	err := newTarget(t, fake).RegisterStation(t.Context(), stationID,
		control.Station{
			OCPPVersion:     control.Version16,
			SecurityProfile: profileCertificate, BasicAuthPassword: nil,
			SerialNumber: "SN-0001", OrganizationName: "Example CPO",
		})
	if err != nil {
		t.Fatal(err)
	}

	update := fake.exchanges[len(fake.exchanges)-oneRequest].object()
	if update["chargePointSerialNumber"] != "SN-0001" {
		t.Errorf("last request = %v, want the serial number", update)
	}
}

// CitrineOS compares the organizationName of a certificate request with the
// variable OrganizationName of the station.
func TestRegisterStationOrganization(t *testing.T) {
	t.Parallel()

	station := control.Station{
		OCPPVersion:     control.Version21,
		SecurityProfile: profileCertificate, BasicAuthPassword: nil,
		SerialNumber: "", OrganizationName: "Example CPO",
	}

	fake := newFake()
	fake.restBody = `{"success":true}`

	err := newTarget(t, fake).RegisterStation(t.Context(), stationID, station)
	if err != nil {
		t.Fatal(err)
	}

	got := fake.last()
	want := "PUT /commands/provisionStationVariables?ocppConnectionName=" +
		stationID + "&setOnCharger=true&tenantId=1"

	if got.line != want ||
		!strings.Contains(string(got.raw), `[{"value":"Example CPO"}]`) {
		t.Errorf("last request = %s %s, want %s", got.line, got.raw, want)
	}

	fake.restBody = `{"success":false}`

	err = newTarget(t, fake).RegisterStation(t.Context(), stationID, station)
	if !errors.Is(err, control.ErrCSMSRefused) {
		t.Errorf("error = %v, want %v", err, control.ErrCSMSRefused)
	}
}

// CitrineOS keeps the password as text, so a password whose bytes are no
// printable ASCII cannot be set.
func TestRegisterStationBinaryPassword(t *testing.T) {
	t.Parallel()

	binary := "00112233445566778899aabbccddeeff"
	for _, password := range []string{binary, "no"} {
		fake := newFake()

		err := newTarget(t, fake).RegisterStation(t.Context(), stationID,
			registration(profileBasicAuth, &password))
		if !errors.Is(err, control.ErrNotSupported) {
			t.Errorf("%q: error = %v, want %v",
				password, err, control.ErrNotSupported)
		}
	}
}

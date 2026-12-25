//go:build !unit && !integration

package control_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/evcorehq/ocpp-conformance/control"
	"github.com/evcorehq/ocpp16types"
)

const (
	profileNone        = 0
	profileTLS         = 2
	profileCertificate = 3
	stationID          = "CP01"
	idTag              = "AABBCC"
	parentIDTag        = "PARENT"
	pathStation        = "/v1/stations/" + stationID
	pathBoot           = pathStation + "/boot-notification"
	pathToken          = "/v1/id-tokens/" + idTag
	pathCommands       = pathStation + "/commands/"
	bodyStation        = `{"ocppVersion":"1.6"}`
	bodyAccepted       = `{"status":"Accepted"}`
	codeInvalid        = "invalid_request"
	headerAuth         = "Authorization"
	bootInterval       = 300
	tooLongIDTag       = 21
	oneMiB             = 1 << 20
	noCalls            = 0
	firstCall          = 0
	secondCall         = 1
	wantOneCall        = 1
	bearerToken        = "secret"
	methodBoot         = "SetBootNotification"
	actionResetTo      = "Reset"
	want204            = "status = %d, want 204"
	password           = "0123456789abcdef"
	jsonEnd            = `"}`
)

type call struct {
	station2 *control.Station
	boot     *control.BootNotification
	token    *control.IDToken
	method   string
	station  string
	idTag    string
	action   string
	payload  string
}

type fakeTarget struct {
	err   error
	calls []call
}

func newFakeTarget(err error) *fakeTarget {
	return &fakeTarget{err: err, calls: nil}
}

func (f *fakeTarget) RegisterStation(
	_ context.Context,
	station string,
	info control.Station,
) error {
	f.calls = append(f.calls, call{
		method: "RegisterStation", station: station, station2: &info,
		boot: nil, idTag: "", token: nil, action: "", payload: "",
	})

	return f.err
}

func (f *fakeTarget) SetBootNotification(
	_ context.Context,
	station string,
	answer control.BootNotification,
) error {
	f.calls = append(f.calls, call{
		method: methodBoot, station2: nil, station: station, boot: &answer,
		idTag: "", token: nil, action: "", payload: "",
	})

	return f.err
}

func (f *fakeTarget) ProvisionIDToken(
	_ context.Context,
	tag string,
	info control.IDToken,
) error {
	f.calls = append(f.calls, call{
		method: "ProvisionIDToken", station2: nil, station: "",
		boot: nil, idTag: tag, token: &info,
		action: "", payload: "",
	})

	return f.err
}

func (f *fakeTarget) SendCommand(
	_ context.Context,
	station, action string,
	payload json.RawMessage,
) error {
	f.calls = append(f.calls, call{
		method: "SendCommand", station2: nil, station: station,
		boot: nil, idTag: "", token: nil, action: action,
		payload: string(payload),
	})

	return f.err
}

type answer struct {
	Error string `json:"error"`
	code  int
}

func serve(
	t *testing.T,
	handler http.Handler,
	method, path, body string,
	header ...string,
) answer {
	t.Helper()

	req := httptest.NewRequestWithContext(
		t.Context(), method, path, strings.NewReader(body))
	if len(header) == len([]string{headerAuth, bearerToken}) {
		req.Header.Set(header[firstCall], header[secondCall])
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	var got answer

	_ = json.Unmarshal(rec.Body.Bytes(), &got)
	got.code = rec.Code

	return got
}

func TestRegisterStation(t *testing.T) {
	t.Parallel()

	target := newFakeTarget(nil)
	handler := control.NewHandler(target, "")

	got := serve(t, handler, http.MethodPut, pathStation, bodyStation)
	if got.code != http.StatusNoContent {
		t.Fatalf(want204, got.code)
	}

	if len(target.calls) != wantOneCall ||
		target.calls[firstCall].station != stationID ||
		target.calls[firstCall].station2.BasicAuthPassword != nil {
		t.Fatalf("calls = %+v, want RegisterStation CP01", target.calls)
	}

	got = serve(t, handler, http.MethodPut, pathStation,
		`{"ocppVersion":"1.6","basicAuthPassword":"`+password+jsonEnd)

	sent := target.calls[secondCall].station2.BasicAuthPassword
	if got.code != http.StatusNoContent || sent == nil || *sent != password {
		t.Fatalf("status = %d, password = %v; want 204 and the password",
			got.code, sent)
	}
}

// The Target learns the version of the station, and may get an action that
// only OCPP 2.x has.
func TestOCPP2Station(t *testing.T) {
	t.Parallel()

	for version, action := range map[string]string{
		control.Version201: "GetBaseReport",
		control.Version21:  "SetDefaultTariff",
	} {
		t.Run(version, func(t *testing.T) {
			t.Parallel()

			checkVersion(t, version, action)
		})
	}
}

func checkVersion(t *testing.T, version, action string) {
	t.Helper()

	target := newFakeTarget(nil)
	handler := control.NewHandler(target, "")

	got := serve(t, handler, http.MethodPut, pathStation,
		`{"ocppVersion":"`+version+jsonEnd)
	if got.code != http.StatusNoContent ||
		target.calls[firstCall].station2.OCPPVersion != version {
		t.Fatalf("status = %d, calls = %+v; want 204 and %s",
			got.code, target.calls, version)
	}

	got = serve(t, handler, http.MethodPost, pathCommands+action, `{}`)
	if got.code != http.StatusAccepted ||
		target.calls[secondCall].action != action {
		t.Errorf("status = %d, calls = %+v; want 202 and %s",
			got.code, target.calls, action)
	}
}

func TestRegisterStationCertificate(t *testing.T) {
	t.Parallel()

	target := newFakeTarget(nil)
	handler := control.NewHandler(target, "")

	got := serve(t, handler, http.MethodPut, pathStation,
		`{"ocppVersion":"1.6","securityProfile":3,`+
			`"serialNumber":"SN-0001","organizationName":"Example CPO"}`)
	if got.code != http.StatusNoContent {
		t.Fatalf(want204, got.code)
	}

	sent := target.calls[firstCall].station2
	if sent.SerialNumber != "SN-0001" ||
		sent.OrganizationName != "Example CPO" {
		t.Errorf("station = %+v, want what the certificate names", sent)
	}
}

func TestRegisterStationSecurityProfile(t *testing.T) {
	t.Parallel()

	for field, want := range map[string]int{
		``:                     profileNone,
		`,"securityProfile":2`: profileTLS,
		`,"securityProfile":3`: profileCertificate,
	} {
		target := newFakeTarget(nil)
		got := serve(t, control.NewHandler(target, ""), http.MethodPut,
			pathStation, `{"ocppVersion":"1.6"`+field+`}`)

		if got.code != http.StatusNoContent {
			t.Fatalf(want204, got.code)
		}

		sent := target.calls[firstCall].station2.SecurityProfile
		if sent != want {
			t.Errorf("%s: profile = %d, want %d", field, sent, want)
		}
	}
}

func TestRegisterStationInvalidSecurityProfile(t *testing.T) {
	t.Parallel()

	for _, value := range []string{`4`, `-1`, `"1"`} {
		target := newFakeTarget(nil)
		got := serve(t, control.NewHandler(target, ""), http.MethodPut,
			pathStation, `{"ocppVersion":"1.6","securityProfile":`+value+`}`)

		if got.code != http.StatusBadRequest || len(target.calls) != noCalls {
			t.Errorf("%s: status = %d, calls = %v; want 400 and no call",
				value, got.code, target.calls)
		}
	}
}

func TestEscapedIDToken(t *testing.T) {
	t.Parallel()

	target := newFakeTarget(nil)
	handler := control.NewHandler(target, "")

	got := serve(t, handler, http.MethodPut, "/v1/id-tokens/a%2Fb",
		bodyAccepted)
	if got.code != http.StatusNoContent ||
		target.calls[firstCall].idTag != "a/b" {
		t.Fatalf("status = %d, calls = %+v; want 204 and a/b",
			got.code, target.calls)
	}
}

func TestSetBootNotification(t *testing.T) {
	t.Parallel()

	target := newFakeTarget(nil)
	handler := control.NewHandler(target, "")

	got := serve(t, handler, http.MethodPut, pathBoot,
		`{"status":"Pending","interval":300}`)
	if got.code != http.StatusNoContent {
		t.Fatalf(want204, got.code)
	}

	boot := *target.calls[firstCall].boot
	if boot.Status != ocpp16types.RegistrationStatusPending ||
		boot.Interval == nil || *boot.Interval != bootInterval {
		t.Fatalf("answer = %+v, want Pending 300", boot)
	}

	got = serve(t, handler, http.MethodPut, pathBoot, bodyAccepted)
	if got.code != http.StatusNoContent ||
		target.calls[secondCall].boot.Interval != nil {
		t.Fatalf("status = %d, call = %+v; want 204 and no interval",
			got.code, target.calls[secondCall])
	}
}

func TestProvisionIDToken(t *testing.T) {
	t.Parallel()

	target := newFakeTarget(nil)
	handler := control.NewHandler(target, "")

	got := serve(t, handler, http.MethodPut, pathToken,
		`{"status":"Blocked","expiryDate":"2030-01-02T03:04:05Z",`+
			`"parentIdTag":"`+parentIDTag+jsonEnd)
	if got.code != http.StatusNoContent {
		t.Fatalf(want204, got.code)
	}

	checkFullToken(t, target.calls[firstCall])

	got = serve(t, handler, http.MethodPut, pathToken, bodyAccepted)

	second := *target.calls[secondCall].token
	if got.code != http.StatusNoContent || second.ExpiryDate != nil ||
		second.GroupID != "" {
		t.Fatalf("status = %d, token = %+v; want 204, no optional fields",
			got.code, second)
	}
}

func checkFullToken(t *testing.T, got call) {
	t.Helper()

	if got.idTag != idTag || got.token == nil ||
		got.token.Status != "Blocked" {
		t.Fatalf("call = %+v, want AABBCC Blocked", got)
	}

	if got.token.ExpiryDate == nil || got.token.Type != "" ||
		got.token.GroupID != parentIDTag {
		t.Fatalf("token = %+v, want expiry date and parent", got.token)
	}
}

// An id token with a type follows the rules of OCPP 2.x: a longer identifier
// than in OCPP 1.6, the statuses of these versions, and a group.
func TestProvisionTypedIDToken(t *testing.T) {
	t.Parallel()

	const (
		uuid = "0f8fad5b-d9cb-469f-a165-70867728950e"
		body = `{"status":"NoCredit","type":"ISO14443","groupId":"` + uuid +
			jsonEnd
	)

	target := newFakeTarget(nil)

	got := serve(t, control.NewHandler(target, ""), http.MethodPut,
		"/v1/id-tokens/"+uuid, body)
	if got.code != http.StatusNoContent {
		t.Fatalf(want204, got.code)
	}

	want := control.IDToken{
		Status: "NoCredit", ExpiryDate: nil, Type: "ISO14443", GroupID: uuid,
		Account: nil,
	}

	sent := target.calls[firstCall]
	if sent.idTag != uuid || !reflect.DeepEqual(*sent.token, want) {
		t.Fatalf("call = %s %+v, want %s %+v",
			sent.idTag, *sent.token, uuid, want)
	}
}

func TestProvisionTypedIDTokenInvalid(t *testing.T) {
	t.Parallel()

	for _, body := range []string{
		`{"status":"Accepted","type":"a type of 21 letters."}`,
		`{"status":"Maybe","type":"Central"}`,
		`{"status":"ConcurrentTx","type":"Central"}`,
		`{"status":"Accepted","type":"Central","groupId":"a group"}`,
		`{"status":"Accepted","type":"Central","parentIdTag":"P"}`,
		`{"status":"Accepted","groupId":"G"}`,
		`{"status":"NoCredit"}`,
		`{"status":"Accepted","account":{"currency":"EUR"}}`,
		`{"status":"Accepted","type":"Central","account":"EUR"}`,
	} {
		target := newFakeTarget(nil)

		got := serve(t, control.NewHandler(target, ""), http.MethodPut,
			pathToken, body)
		if got.code != http.StatusBadRequest || len(target.calls) != noCalls {
			t.Errorf("%s: status = %d, want 400", body, got.code)
		}
	}
}

func TestSendCommand(t *testing.T) {
	t.Parallel()

	target := newFakeTarget(nil)
	handler := control.NewHandler(target, "")

	got := serve(t, handler, http.MethodPost,
		pathCommands+"RemoteStartTransaction", ` {"idTag":"`+idTag+jsonEnd)
	if got.code != http.StatusAccepted {
		t.Fatalf("status = %d, want 202", got.code)
	}

	first := target.calls[firstCall]
	if first.action != "RemoteStartTransaction" ||
		first.station != stationID || !strings.Contains(first.payload, idTag) {
		t.Fatalf("call = %+v", first)
	}
}

type invalidCase struct {
	name, method, path, body string
	code                     int
	errCode                  string
}

func invalidCases() []invalidCase {
	cases := []invalidCase{
		{
			"version", http.MethodPut, pathStation,
			`{"ocppVersion":"2.0"}`, http.StatusNotImplemented,
			"not_supported",
		},
		{
			"station body", http.MethodPut, pathStation, `{`,
			http.StatusBadRequest, codeInvalid,
		},
		{
			"boot status", http.MethodPut, pathBoot, `{"status":"Maybe"}`,
			http.StatusBadRequest, codeInvalid,
		},
		{
			"boot interval", http.MethodPut, pathBoot,
			`{"status":"Accepted","interval":-1}`,
			http.StatusBadRequest, codeInvalid,
		},
		{
			"boot body", http.MethodPut, pathBoot, `[]`,
			http.StatusBadRequest, codeInvalid,
		},
	}

	cases = append(cases, invalidTokenCases()...)

	return append(cases, invalidCommandCases()...)
}

func invalidTokenCases() []invalidCase {
	tooLong := strings.Repeat("A", tooLongIDTag)

	return []invalidCase{
		{
			"id tag too long", http.MethodPut, "/v1/id-tokens/" + tooLong,
			bodyAccepted, http.StatusBadRequest, codeInvalid,
		},
		{
			"token body", http.MethodPut, pathToken, `nope`,
			http.StatusBadRequest, codeInvalid,
		},
		{
			"token status", http.MethodPut, pathToken, `{"status":"Fine"}`,
			http.StatusBadRequest, codeInvalid,
		},
		{
			"token expiry", http.MethodPut, pathToken,
			`{"status":"Accepted","expiryDate":"tomorrow"}`,
			http.StatusBadRequest, codeInvalid,
		},
		{
			"token parent", http.MethodPut, pathToken,
			`{"status":"Accepted","parentIdTag":"` + tooLong + jsonEnd,
			http.StatusBadRequest, codeInvalid,
		},
	}
}

func invalidCommandCases() []invalidCase {
	bigValue := strings.Repeat("a", oneMiB)

	return []invalidCase{
		{
			"unknown action", http.MethodPost, pathCommands + "Authorize",
			`{}`, http.StatusBadRequest, codeInvalid,
		},
		{
			"payload array", http.MethodPost, pathCommands + actionResetTo,
			`["Hard"]`, http.StatusBadRequest, codeInvalid,
		},
		{
			"payload broken", http.MethodPost, pathCommands + actionResetTo,
			`{"type":`, http.StatusBadRequest, codeInvalid,
		},
		{
			"payload too big", http.MethodPost, pathCommands + actionResetTo,
			`{"x":"` + bigValue + jsonEnd, http.StatusBadRequest, codeInvalid,
		},
	}
}

func checkInvalid(t *testing.T, test invalidCase) {
	t.Helper()

	target := newFakeTarget(nil)
	got := serve(t, control.NewHandler(target, ""),
		test.method, test.path, test.body)

	if got.code != test.code || got.Error != test.errCode {
		t.Fatalf("got %d %q, want %d %q",
			got.code, got.Error, test.code, test.errCode)
	}

	if len(target.calls) != noCalls {
		t.Fatalf("target called: %+v", target.calls)
	}
}

func TestInvalidRequests(t *testing.T) {
	t.Parallel()

	for _, test := range invalidCases() {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			checkInvalid(t, test)
		})
	}
}

func TestTargetErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		err     error
		errCode string
		code    int
	}{
		{
			fmt.Errorf("x: %w", control.ErrUnknownStation), "unknown_station",
			http.StatusNotFound,
		},
		{control.ErrNotSupported, "not_supported", http.StatusNotImplemented},
		{control.ErrCSMSRefused, "csms_refused", http.StatusBadGateway},
		{
			control.ErrCSMSUnavailable, "csms_unavailable",
			http.StatusServiceUnavailable,
		},
		{context.Canceled, "csms_refused", http.StatusBadGateway},
	}

	for _, test := range tests {
		got := serve(t, control.NewHandler(newFakeTarget(test.err), ""),
			http.MethodPut, pathStation, bodyStation)
		if got.code != test.code || got.Error != test.errCode {
			t.Errorf("%v: got %d %q, want %d %q",
				test.err, got.code, got.Error, test.code, test.errCode)
		}
	}
}

func TestBearerToken(t *testing.T) {
	t.Parallel()

	target := newFakeTarget(nil)
	handler := control.NewHandler(target, bearerToken)

	got := serve(t, handler, http.MethodPut, pathStation, bodyStation)
	if got.code != http.StatusUnauthorized || got.Error != "unauthorized" {
		t.Fatalf("no token: got %d %q, want 401 unauthorized",
			got.code, got.Error)
	}

	got = serve(t, handler, http.MethodPut, pathStation, bodyStation,
		headerAuth, "Bearer "+bearerToken)
	if got.code != http.StatusNoContent || len(target.calls) != wantOneCall {
		t.Fatalf("with token: got %d, calls %d; want 204 and one call",
			got.code, len(target.calls))
	}
}

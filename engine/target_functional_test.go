//go:build !unit && !integration

package engine_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/evcorehq/ocpp-conformance/control"
	"github.com/evcorehq/ocpp-conformance/engine"
	"github.com/evcorehq/ocpp16types"
)

const (
	statusAccepted = "Accepted"
	stationID      = "CP01"
	tagPlain       = "AABBCC"
	tagSlash       = "AB/C?D"
	pathPlain      = "/tokens/AABBCC"
	pathSlash      = "/tokens/AB%2FC%3FD"
	stateField     = "status"
	expiry         = "2027-01-01T00:00:00Z"
	parent         = "PARENT"
	errFmt         = "error = %v, want %v"
)

// tokenAPI records the last request to the token API of the reference
// CSMS and answers each request with status.
type tokenAPI struct {
	status  int
	method  string
	rawPath string
	body    map[string]any
}

func newAPI(status int) *tokenAPI {
	return &tokenAPI{status: status, method: "", rawPath: "", body: nil}
}

func (api *tokenAPI) ServeHTTP(writer http.ResponseWriter, req *http.Request) {
	api.method = req.Method
	api.rawPath = req.URL.EscapedPath()

	data, _ := io.ReadAll(req.Body)
	_ = json.Unmarshal(data, &api.body)

	writer.WriteHeader(api.status)
}

func newTarget(t *testing.T, api http.Handler) *engine.Target {
	t.Helper()

	srv := httptest.NewServer(api)
	t.Cleanup(srv.Close)

	target, err := engine.New(engine.Config{
		WebPaymentSecret: "",
		Administration:   newAdministration(nil),
		HTTPClient:       srv.Client(),
		ReferenceCSMSURL: srv.URL + "/",
		CommandDone:      nil,
		CommandWait:      engine.DefaultCommandWait,
	})
	if err != nil {
		t.Fatal(err)
	}

	return target
}

func statusOnly(status string) control.IDToken {
	return control.IDToken{
		Status: status, ExpiryDate: nil, Type: "", GroupID: "", Account: nil,
	}
}

// checkPut provisions tag with status and checks the request that the
// token API got.
func checkPut(
	t *testing.T,
	tag, wantPath, status string,
) {
	t.Helper()

	api := newAPI(http.StatusOK)
	target := newTarget(t, api)

	err := target.ProvisionIDToken(
		t.Context(),
		tag,
		statusOnly(status),
	)
	if err != nil {
		t.Fatal(err)
	}

	if api.method != http.MethodPut || api.rawPath != wantPath {
		t.Errorf("request = %s %s, want PUT %s",
			api.method, api.rawPath, wantPath)
	}

	if api.body[stateField] != status {
		t.Errorf("body = %v, want status %s", api.body, status)
	}
}

func TestProvisionIDTokenPutsTheStatus(t *testing.T) {
	t.Parallel()

	checkPut(t, tagPlain, pathPlain, statusAccepted)
}

// An idTag may hold "/" and "?" (OCPP 1.6 section 7.28): they stay in
// one path segment.
func TestProvisionIDTokenEscapesTheIDTag(t *testing.T) {
	t.Parallel()

	checkPut(t, tagSlash, pathSlash, "Blocked")
}

func TestProvisionIDTokenRefusesWhatTheTableCannotHold(t *testing.T) {
	t.Parallel()

	api := newAPI(http.StatusOK)
	target := newTarget(t, api)

	date, err := ocpp16types.NewDateTime(expiry)
	if err != nil {
		t.Fatal(err)
	}

	withExpiry := statusOnly(statusAccepted)
	withExpiry.ExpiryDate = &date

	err = target.ProvisionIDToken(t.Context(), tagPlain, withExpiry)
	if !errors.Is(err, control.ErrNotSupported) {
		t.Errorf(errFmt, err, control.ErrNotSupported)
	}

	if api.method != "" {
		t.Errorf("sent %s %s, want no request", api.method, api.rawPath)
	}
}

func TestProvisionIDTokenPutsTheParentAsGroup(t *testing.T) {
	t.Parallel()

	api := newAPI(http.StatusOK)
	info := statusOnly(statusAccepted)
	info.GroupID = parent

	err := newTarget(t, api).ProvisionIDToken(
		t.Context(), tagPlain, info)
	if err != nil {
		t.Fatal(err)
	}

	if api.body["groupId"] != parent {
		t.Errorf("body = %v, want group %s", api.body, parent)
	}
}

func TestProvisionIDTokenRefused(t *testing.T) {
	t.Parallel()

	statuses := []int{
		http.StatusBadRequest, http.StatusInternalServerError,
	}
	accepted := statusOnly(statusAccepted)

	for _, status := range statuses {
		target := newTarget(t, newAPI(status))

		err := target.ProvisionIDToken(
			t.Context(),
			tagPlain,
			accepted,
		)
		if !errors.Is(err, control.ErrCSMSRefused) {
			t.Errorf("status %d: "+errFmt, status, err, control.ErrCSMSRefused)
		}
	}
}

func TestProvisionIDTokenUnavailable(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()

	target, err := engine.New(
		engine.Config{
			WebPaymentSecret: "",
			Administration:   newAdministration(nil),
			HTTPClient:       nil, CommandDone: nil,
			ReferenceCSMSURL: srv.URL, CommandWait: engine.DefaultCommandWait,
		})
	if err != nil {
		t.Fatal(err)
	}

	accepted := statusOnly(statusAccepted)

	err = target.ProvisionIDToken(t.Context(), tagPlain, accepted)
	if !errors.Is(err, control.ErrCSMSUnavailable) {
		t.Errorf(errFmt, err, control.ErrCSMSUnavailable)
	}
}

// The reference CSMS needs an interval, so an answer without one gets the
// default.
func TestSetBootNotification(t *testing.T) {
	t.Parallel()

	const (
		statusAccepted  = "Accepted"
		pendingInterval = 5
		intervalField   = "interval"
	)

	given := pendingInterval

	for _, test := range []struct {
		interval *int
		want     float64
	}{
		{interval: &given, want: pendingInterval},
		{interval: nil, want: engine.DefaultInterval},
	} {
		api := newAPI(http.StatusOK)

		err := newTarget(t, api).SetBootNotification(t.Context(), stationID,
			control.BootNotification{
				Status:   ocpp16types.RegistrationStatusPending,
				Interval: test.interval,
			})
		if err != nil {
			t.Fatal(err)
		}

		if api.method != http.MethodPut ||
			api.rawPath != "/stations/CP01/boot-notification" ||
			api.body[stateField] != "Pending" ||
			api.body[intervalField] != test.want {
			t.Errorf("request = %s %s %v, want Pending and %v",
				api.method, api.rawPath, api.body, test.want)
		}
	}
}

func TestNewRefusesARelativeURL(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{"", "reference-csms:8081", "/tokens"} {
		_, err := engine.New(engine.Config{
			WebPaymentSecret: "",
			Administration:   newAdministration(nil),
			HTTPClient:       nil, CommandDone: nil,
			ReferenceCSMSURL: raw, CommandWait: engine.DefaultCommandWait,
		})
		if !errors.Is(err, engine.ErrConfig) {
			t.Errorf("New(%q) = %v, want ErrConfig", raw, err)
		}
	}
}

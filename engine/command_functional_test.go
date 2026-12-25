//go:build !unit && !integration

package engine_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/evcorehq/ocpp-conformance/control"
	"github.com/evcorehq/ocpp-conformance/engine"
)

const (
	actionReset   = "Reset"
	payloadReset  = `{"type":"Hard"}`
	pathReset     = "/stations/CP01/commands/Reset"
	pathSlashed   = "/stations/CP%2F01/commands/Reset"
	slashedID     = "CP/01"
	shortWait     = 50 * time.Millisecond
	doneTimeout   = 5 * time.Second
	commandBuffer = 1
)

// commandAPI answers each command with status, after it gets release
// (or at once, when release is nil), and records the request.
type commandAPI struct {
	release chan struct{}
	seen    chan string
	body    string
	status  int
}

func newCommandAPI(status int, release chan struct{}) *commandAPI {
	return &commandAPI{
		release: release,
		seen:    make(chan string, commandBuffer),
		status:  status,
		body:    "",
	}
}

func (api *commandAPI) ServeHTTP(
	writer http.ResponseWriter,
	req *http.Request,
) {
	body, _ := io.ReadAll(req.Body)
	api.seen <- request(req.Method, req.URL.EscapedPath(), string(body))

	if api.release != nil {
		<-api.release
	}

	writer.WriteHeader(api.status)
	_, _ = io.WriteString(writer, api.body)
}

type outcome struct {
	station, action string
	err             error
}

func newCommandTarget(
	t *testing.T,
	api http.Handler,
	done chan outcome,
) *engine.Target {
	t.Helper()

	srv := httptest.NewServer(api)
	t.Cleanup(srv.Close)

	target, err := engine.New(engine.Config{
		WebPaymentSecret: "",
		Administration:   newAdministration(nil),
		HTTPClient:       srv.Client(),
		CommandDone: func(station, action string, err error) {
			done <- outcome{station: station, action: action, err: err}
		},
		ReferenceCSMSURL: srv.URL,
		CommandWait:      shortWait,
	})
	if err != nil {
		t.Fatal(err)
	}

	return target
}

func sendReset(t *testing.T, target *engine.Target, station string) error {
	t.Helper()

	//nolint:wrapcheck // the test checks the error as SendCommand returns it
	return target.SendCommand(
		t.Context(), station, actionReset, json.RawMessage(payloadReset))
}

// request writes one request as "METHOD path body".
func request(method, path, body string) string {
	return method + " " + path + " " + body
}

func TestSendCommandPostsThePayload(t *testing.T) {
	t.Parallel()

	api := newCommandAPI(http.StatusOK, nil)
	target := newCommandTarget(t, api, make(chan outcome, commandBuffer))

	err := sendReset(t, target, stationID)
	if err != nil {
		t.Fatal(err)
	}

	want := request(http.MethodPost, pathReset, payloadReset)
	if got := <-api.seen; got != want {
		t.Errorf("request = %q, want %q", got, want)
	}
}

func TestSendCommandEscapesTheStationID(t *testing.T) {
	t.Parallel()

	api := newCommandAPI(http.StatusOK, nil)
	target := newCommandTarget(t, api, make(chan outcome, commandBuffer))

	err := sendReset(t, target, slashedID)
	if err != nil {
		t.Fatal(err)
	}

	want := request(http.MethodPost, pathSlashed, payloadReset)
	if got := <-api.seen; got != want {
		t.Errorf("request = %q, want %q", got, want)
	}
}

// The station answers the CALL only after the control call returns, so
// SendCommand must not wait for the station's answer.
func TestSendCommandReturnsBeforeTheStationAnswers(t *testing.T) {
	t.Parallel()

	release := make(chan struct{})
	done := make(chan outcome, commandBuffer)
	target := newCommandTarget(t, newCommandAPI(http.StatusOK, release), done)

	err := sendReset(t, target, stationID)
	if err != nil {
		t.Fatalf("SendCommand = %v, want nil while the CALL is pending", err)
	}

	close(release)

	select {
	case got := <-done:
		if got.station != stationID || got.action != actionReset ||
			got.err != nil {
			t.Errorf("CommandDone = %+v, want %s %s nil",
				got, stationID, actionReset)
		}
	case <-time.After(doneTimeout):
		t.Fatal("CommandDone was not called")
	}
}

// A CALLERROR (502) or a station that never answers (504) still means
// the CSMS sent the CALL: the wire decides the story.
func TestSendCommandSentButNotConfirmed(t *testing.T) {
	t.Parallel()

	for _, status := range []int{
		http.StatusBadGateway, http.StatusGatewayTimeout,
	} {
		api := newCommandAPI(status, nil)
		target := newCommandTarget(t, api, make(chan outcome, commandBuffer))

		err := sendReset(t, target, stationID)
		if err != nil {
			t.Errorf("status %d: SendCommand = %v, want nil", status, err)
		}
	}
}

func TestSendCommandEarlyErrors(t *testing.T) {
	t.Parallel()

	cases := []struct {
		want   error
		body   string
		status int
	}{
		{
			want:   control.ErrNotSupported,
			body:   `{"error":"no such action"}`,
			status: http.StatusNotFound,
		},
		{
			want:   control.ErrUnknownStation,
			body:   `{"error":"no such station"}`,
			status: http.StatusNotFound,
		},
		{
			want:   control.ErrCSMSUnavailable,
			body:   `{"error":"no such route"}`,
			status: http.StatusNotFound,
		},
		{
			want:   control.ErrCSMSUnavailable,
			body:   "",
			status: http.StatusNotFound,
		},
		{
			want:   control.ErrCSMSRefused,
			body:   `{"error":"engine failed"}`,
			status: http.StatusBadGateway,
		},
		{
			want:   control.ErrCSMSRefused,
			body:   `{"error":"bad payload"}`,
			status: http.StatusBadRequest,
		},
		{
			want:   control.ErrCSMSRefused,
			body:   `{"error":"not connected"}`,
			status: http.StatusServiceUnavailable,
		},
	}

	for _, test := range cases {
		api := newCommandAPI(test.status, nil)
		api.body = test.body
		target := newCommandTarget(t, api, make(chan outcome, commandBuffer))

		err := sendReset(t, target, stationID)
		if !errors.Is(err, test.want) {
			t.Errorf("status %d %s: "+errFmt, test.status, test.body, err,
				test.want)
		}
	}
}

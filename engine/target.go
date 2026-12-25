package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/evcorehq/ocpp-conformance/control"
	"github.com/evcorehq/ocppapi/admin"
)

// ErrConfig means a [Config] field is missing or wrong.
var ErrConfig = errors.New("engine: invalid config")

const (
	// maxAnswerBytes bounds how much of an answer body the target reads.
	maxAnswerBytes = 1 << 16
	// DefaultCommandWait is how long SendCommand waits for an early
	// answer when [Config] sets none.
	DefaultCommandWait = 2 * time.Second
	// DefaultInterval is the interval in seconds of a BootNotification
	// answer that names none. It is the default of the reference CSMS.
	DefaultInterval = 60
	// doneBuffer lets the command request finish after SendCommand
	// returned.
	doneBuffer = 1
	// noWait is a CommandWait that asks for the default.
	noWait = 0
)

// Config is the configuration of a [Target].
type Config struct {
	// HTTPClient sends the requests. Its Timeout bounds a command too.
	// nil means [http.DefaultClient].
	HTTPClient *http.Client
	// CommandDone, when not nil, gets the outcome of each command whose
	// request outlived SendCommand (see [Target.SendCommand]).
	CommandDone func(stationID, action string, err error)
	// Administration is the client of the engine's Administration API,
	// which registers the stations. Required.
	Administration admin.AdministrationServiceClient
	// ReferenceCSMSURL is the base URL of the HTTP API of the reference
	// CSMS (token API and operator commands), for example
	// http://reference-csms:8081.
	ReferenceCSMSURL string
	// WebPaymentSecret is the shared secret of the QR codes: the
	// OCPP_WEB_PAYMENT_SECRET of the reference CSMS. When it is empty,
	// ScanQRCode returns [control.ErrNotSupported].
	WebPaymentSecret string
	// CommandWait is how long SendCommand waits for an early answer. 0
	// means [DefaultCommandWait].
	CommandWait time.Duration
}

// Target implements [control.Target] for the evcore OCPP engine.
type Target struct {
	client      *http.Client
	admin       admin.AdministrationServiceClient
	commandDone func(stationID, action string, err error)
	base        string
	secret      string
	commandWait time.Duration
}

var _ control.Target = (*Target)(nil)

// New returns a [Target] for cfg.
func New(cfg Config) (*Target, error) {
	base, err := url.Parse(cfg.ReferenceCSMSURL)
	if err != nil || base.Scheme == "" || base.Host == "" {
		return nil, fmt.Errorf(
			"%w: ReferenceCSMSURL %q is not an absolute URL",
			ErrConfig, cfg.ReferenceCSMSURL)
	}

	if cfg.Administration == nil {
		return nil, fmt.Errorf("%w: Administration is nil", ErrConfig)
	}

	client := cfg.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}

	wait := cfg.CommandWait
	if wait <= noWait {
		wait = DefaultCommandWait
	}

	return &Target{
		client:      client,
		admin:       cfg.Administration,
		commandDone: cfg.CommandDone,
		base:        strings.TrimSuffix(base.String(), "/"),
		secret:      cfg.WebPaymentSecret,
		commandWait: wait,
	}, nil
}

// SetBootNotification sets the answer in the reference CSMS:
// PUT /stations/{id}/boot-notification. That API needs an interval, so an
// answer without one gets [DefaultInterval].
func (t *Target) SetBootNotification(
	ctx context.Context,
	stationID string,
	answer control.BootNotification,
) error {
	interval := DefaultInterval
	if answer.Interval != nil {
		interval = *answer.Interval
	}

	body, err := json.Marshal(map[string]any{
		"status": answer.Status.String(), "interval": interval,
	})
	if err != nil {
		return fmt.Errorf("encode BootNotification answer: %w", err)
	}

	endpoint := t.base + "/stations/" + url.PathEscape(stationID) +
		"/boot-notification"

	return t.send(ctx, http.MethodPut, endpoint, body, storeError)
}

// SendCommand asks the reference CSMS to send the action to the station:
// POST /stations/{id}/commands/{action} with the request payload, which
// the reference CSMS passes to the Command API of the station's version.
//
// The reference CSMS answers only once the station has answered the
// CALL, but in a story the station answers only after the control call
// returns. So SendCommand waits CommandWait for an early answer, such as
// an unknown action or a station that is not connected, and returns it.
// When none comes, the CALL is on its way: SendCommand returns nil and
// the request finishes in the background, reporting to CommandDone. The
// story's verdict comes from the wire either way (Octane ADR 0021).
func (t *Target) SendCommand(
	ctx context.Context,
	stationID, action string,
	payload json.RawMessage,
) error {
	endpoint := t.base + "/stations/" + url.PathEscape(stationID) +
		"/commands/" + url.PathEscape(action)

	return t.inBackground(
		ctx,
		stationID,
		action,
		func(ctx context.Context) error {
			return t.send(ctx, http.MethodPost, endpoint, payload, commandError)
		},
	)
}

// The error texts of the reference CSMS command API that SendCommand
// tells apart. Its answers carry them as {"error": "..."}.
const (
	// csmsNoAction is the 404 for an action the API does not know.
	csmsNoAction = "no such action"
	// csmsNoStation is the 404 for a station that the engine does not know.
	csmsNoStation = "no such station"
	// csmsEngineFailed is the 502 for an engine error other than the
	// station's CALLERROR; the CALL may never have been sent.
	csmsEngineFailed = "engine failed"
)

// commandError maps an answer of the reference CSMS command API to the
// control errors. A CALLERROR (502) or no answer (504) from the station
// still means the CSMS sent the CALL, so neither is an error here. A 502
// "engine failed" may mean no CALL went out, so it is a refusal. A 404
// is "not supported" only for an unknown action: a 404 for an unknown
// route means a wrong URL or an old reference CSMS, so it must not pass
// for a skipped story.
func commandError(status int, answer []byte) error {
	reason := errorText(answer)

	switch {
	case status == http.StatusOK, status == http.StatusGatewayTimeout,
		status == http.StatusBadGateway && reason != csmsEngineFailed:
		return nil
	case status == http.StatusNotFound && reason == csmsNoAction:
		return fmt.Errorf("%w: the reference CSMS cannot send this action: %s",
			control.ErrNotSupported, answer)
	case status == http.StatusNotFound && reason == csmsNoStation:
		return fmt.Errorf("%w: %s", control.ErrUnknownStation, answer)
	case status == http.StatusNotFound:
		return fmt.Errorf("%w: the reference CSMS has no command API here: %s",
			control.ErrCSMSUnavailable, answer)
	default:
		return fmt.Errorf("%w: status %d: %s",
			control.ErrCSMSRefused, status, answer)
	}
}

// errorText returns the "error" member of an error answer, or "" when the
// answer has none.
func errorText(answer []byte) string {
	var body struct {
		Error string `json:"error"`
	}

	_ = json.Unmarshal(answer, &body)

	return body.Error
}

// storeError maps an answer of the token API or of the BootNotification API
// to the control errors.
func storeError(status int, answer []byte) error {
	if status >= http.StatusOK && status < http.StatusMultipleChoices {
		return nil
	}

	return fmt.Errorf("%w: status %d: %s",
		control.ErrCSMSRefused, status, answer)
}

// ProvisionIDToken stores the id token with its status in the token table
// of the reference CSMS, with its group and its account. The token API
// keeps no expiry date: that gets [control.ErrNotSupported], never a silent
// drop.
func (t *Target) ProvisionIDToken(
	ctx context.Context,
	idToken string,
	token control.IDToken,
) error {
	if token.ExpiryDate != nil {
		return fmt.Errorf("%w: the token API stores no expiryDate",
			control.ErrNotSupported)
	}

	entry := map[string]any{}

	// The members of the account have the names of the token API.
	if token.Account != nil {
		err := json.Unmarshal(token.Account, &entry)
		if err != nil {
			return fmt.Errorf("decode account: %w", err)
		}
	}

	entry["status"] = token.Status
	if token.GroupID != "" {
		entry["groupId"] = token.GroupID
	}

	body, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("encode token: %w", err)
	}

	// The id goes into one path segment, percent-encoded: an id token may
	// hold "/", "?" or "#" (OCPP 1.6 section 7.28, CiString20Type).
	endpoint := t.base + "/tokens/" + url.PathEscape(idToken)

	return t.send(ctx, http.MethodPut, endpoint, body, storeError)
}

// send sends one request with a JSON body and maps the answer with
// check. A request that gets no answer wraps [control.ErrCSMSUnavailable].
func (t *Target) send(
	ctx context.Context,
	method, endpoint string,
	body []byte,
	check func(status int, answer []byte) error,
) error {
	req, err := http.NewRequestWithContext(
		ctx, method, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("%w: %s %s: %w",
			control.ErrCSMSUnavailable, method, endpoint, err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := t.client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %s %s: %w",
			control.ErrCSMSUnavailable, method, endpoint, err)
	}
	defer resp.Body.Close() //nolint:errcheck // the body is read below

	answer, _ := io.ReadAll(io.LimitReader(resp.Body, maxAnswerBytes))

	err = check(resp.StatusCode, answer)
	if err != nil {
		return fmt.Errorf("%s %s: %w", method, endpoint, err)
	}

	return nil
}

// inBackground calls request, which makes the CSMS send action to the station.
// It returns the error of request when that comes within CommandWait. Otherwise
// it returns nil, and CommandDone gets the outcome.
func (t *Target) inBackground(
	ctx context.Context,
	stationID, action string,
	request func(ctx context.Context) error,
) error {
	done := make(chan error, doneBuffer)

	// The request must outlive the control call that started it.
	go func() { done <- request(context.WithoutCancel(ctx)) }()

	timer := time.NewTimer(t.commandWait)
	defer timer.Stop()

	select {
	case err := <-done:
		return err
	case <-timer.C:
	case <-ctx.Done():
	}

	go func() {
		err := <-done
		if t.commandDone != nil {
			t.commandDone(stationID, action, err)
		}
	}()

	return nil
}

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

	"github.com/evcorehq/ocpp-conformance/control"
	"github.com/evcorehq/ocpp16types"
)

// ErrConfig means a [Config] field is missing or wrong.
var ErrConfig = errors.New("engine: invalid config")

// maxAnswerBytes bounds how much of an answer body the target reads.
const maxAnswerBytes = 1 << 16

// Config is the configuration of a [Target].
type Config struct {
	// HTTPClient sends the requests. nil means [http.DefaultClient].
	HTTPClient *http.Client
	// TokenAPIURL is the base URL of the token API of the reference CSMS,
	// for example http://reference-csms:8081.
	TokenAPIURL string
}

// Target implements [control.Target] for the evcore OCPP engine.
type Target struct {
	client *http.Client
	tokens *url.URL
}

var _ control.Target = (*Target)(nil)

// New returns a [Target] for cfg.
func New(cfg Config) (*Target, error) {
	tokens, err := url.Parse(cfg.TokenAPIURL)
	if err != nil || tokens.Scheme == "" || tokens.Host == "" {
		return nil, fmt.Errorf("%w: TokenAPIURL %q is not an absolute URL",
			ErrConfig, cfg.TokenAPIURL)
	}

	client := cfg.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}

	return &Target{client: client, tokens: tokens}, nil
}

// RegisterStation returns [control.ErrNotSupported] until the engine has
// a public API to register a station.
func (*Target) RegisterStation(
	context.Context, string, control.Station,
) error {
	return fmt.Errorf("%w: register a station: no engine API yet",
		control.ErrNotSupported)
}

// SetBootNotification returns [control.ErrNotSupported] until the
// reference CSMS can set the BootNotification answer of a station.
func (*Target) SetBootNotification(
	context.Context, string, control.BootNotification,
) error {
	return fmt.Errorf("%w: set the BootNotification answer: no engine API yet",
		control.ErrNotSupported)
}

// SendCommand returns [control.ErrNotSupported] until the engine's 1.6
// Command API exists.
func (*Target) SendCommand(
	context.Context, string, string, json.RawMessage,
) error {
	return fmt.Errorf("%w: send a command: no engine Command API yet",
		control.ErrNotSupported)
}

// ProvisionIDToken stores the id token with its status in the token table
// of the reference CSMS. The token API keeps a status only: an expiry date
// or a parent id tag gets [control.ErrNotSupported], never a silent drop.
func (t *Target) ProvisionIDToken(
	ctx context.Context,
	idTag ocpp16types.IdToken,
	info control.IDToken,
) error {
	if info.ExpiryDate != nil || info.ParentIDTag != nil {
		return fmt.Errorf(
			"%w: the token API stores no expiryDate or parentIdTag",
			control.ErrNotSupported,
		)
	}

	body, err := json.Marshal(map[string]string{
		"status": info.Status.String(),
	})
	if err != nil {
		return fmt.Errorf("encode token: %w", err)
	}

	// The id goes into one path segment, percent-encoded: an idTag may
	// hold "/", "?" or "#" (OCPP 1.6 section 7.28, CiString20Type).
	endpoint := strings.TrimSuffix(t.tokens.String(), "/") +
		"/tokens/" + url.PathEscape(idTag.String())

	return t.put(ctx, endpoint, body)
}

// put sends one PUT request and maps the answer to the control errors.
func (t *Target) put(ctx context.Context, endpoint string, body []byte) error {
	req, err := http.NewRequestWithContext(
		ctx, http.MethodPut, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("%w: PUT %s: %w",
			control.ErrCSMSUnavailable, endpoint, err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := t.client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: PUT %s: %w",
			control.ErrCSMSUnavailable, endpoint, err)
	}
	defer resp.Body.Close() //nolint:errcheck // the body is read below

	answer, _ := io.ReadAll(io.LimitReader(resp.Body, maxAnswerBytes))

	if resp.StatusCode < http.StatusOK ||
		resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("%w: PUT %s: status %d: %s",
			control.ErrCSMSRefused, endpoint, resp.StatusCode, answer)
	}

	return nil
}

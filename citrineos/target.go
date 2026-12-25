package citrineos

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/evcorehq/ocpp-conformance/control"
	"github.com/evcorehq/ocpp16types"
)

// ErrConfig means a [Config] field is missing or wrong.
var ErrConfig = errors.New("citrineos: invalid config")

const (
	// idTokenType is the CitrineOS id token type the adapter stores. OCPP
	// 1.6 has no token type; Central is the default of the CitrineOS
	// operator UI.
	idTokenType = "Central"
	// protocol is the CitrineOS protocol of a station the adapter
	// registers.
	protocol = "ocpp1.6"
	// adminRole is the CitrineOS role of the REST token.
	adminRole = "admin"
	// minTenantID is the lowest CitrineOS tenant id.
	minTenantID = 1
	// noID is the id of a row that does not exist.
	noID = 0
	// noStatus is the HTTP status of a request that got no answer.
	noStatus = 0
)

// Column and variable names of the GraphQL requests.
const (
	fieldTenantID  = "tenantId"
	fieldConnName  = "ocppConnectionName"
	fieldCreatedAt = "createdAt"
	fieldUpdatedAt = "updatedAt"
	varID          = "id"
	varObject      = "object"
)

// Config is the configuration of a [Target].
type Config struct {
	// HTTPClient sends the requests. nil means [http.DefaultClient].
	HTTPClient *http.Client
	// Now returns the current time, for the createdAt and updatedAt
	// columns. nil means [time.Now].
	Now func() time.Time
	// APIURL is the base URL of the CitrineOS REST API, for example
	// http://citrine:8080.
	APIURL string
	// GraphQLURL is the URL of the CitrineOS GraphQL API, for example
	// http://graphql-engine:8080/v1/graphql.
	GraphQLURL string
	// GraphQLAdminSecret is sent as the x-hasura-admin-secret header when
	// it is not empty.
	GraphQLAdminSecret string
	// TenantID is the CitrineOS tenant of the stations and tokens.
	// CitrineOS's default tenant is 1.
	TenantID int
}

// Target implements [control.Target] for CitrineOS v2.1.0.
type Target struct {
	client *http.Client
	now    func() time.Time
	cfg    Config

	mu    sync.Mutex
	token string
}

var _ control.Target = (*Target)(nil)

// New returns a [Target] for cfg.
func New(cfg Config) (*Target, error) {
	err := checkURL("APIURL", cfg.APIURL)
	if err == nil {
		err = checkURL("GraphQLURL", cfg.GraphQLURL)
	}

	if err != nil {
		return nil, err
	}

	if cfg.TenantID < minTenantID {
		return nil, fmt.Errorf("%w: TenantID %d must be at least %d",
			ErrConfig, cfg.TenantID, minTenantID)
	}

	client := cfg.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}

	now := cfg.Now
	if now == nil {
		now = time.Now
	}

	return &Target{
		client: client,
		now:    now,
		cfg:    cfg,
		mu:     sync.Mutex{},
		token:  "",
	}, nil
}

func checkURL(name, raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return fmt.Errorf("%w: %s %q is not an absolute URL",
			ErrConfig, name, raw)
	}

	return nil
}

// RegisterStation creates the charging station in CitrineOS unless it
// exists already. When station sets a basic-auth password, it stores the
// password with POST /commands/setStationPassword, with setOnCharger set:
// the password is stored for the station's authentication and nothing is
// sent to the station.
//
// CitrineOS keeps no security profile for each station: the port that the
// station connects to sets it. So the profile needs no request. In profile 3
// it compares the commonName of the client certificate with the
// chargePointSerialNumber of the station, so RegisterStation stores the
// serial number. It does not check the organizationName.
func (t *Target) RegisterStation(
	ctx context.Context,
	stationID string,
	station control.Station,
) error {
	err := t.ensureStation(ctx, stationID)
	if err != nil {
		return err
	}

	if station.SerialNumber != "" {
		err = t.setSerialNumber(ctx, stationID, station.SerialNumber)
		if err != nil {
			return err
		}
	}

	if station.BasicAuthPassword == nil {
		return nil
	}

	password, err := passwordText(*station.BasicAuthPassword)
	if err != nil {
		return err
	}

	return t.setPassword(ctx, stationID, password)
}

// passwordText returns the password that password holds in hexadecimal
// form, as AuthorizationKey does (OCPP 1.6 Security Whitepaper section
// 2.3). CitrineOS stores the password as text and compares it with the
// text of the Authorization header, so it cannot hold a password whose
// bytes are not printable ASCII: that gets [control.ErrNotSupported].
func passwordText(password string) (string, error) {
	decoded, err := hex.DecodeString(password)
	if err != nil {
		return "", fmt.Errorf("%w: a password that is not hexadecimal",
			control.ErrNotSupported)
	}

	for _, char := range decoded {
		if char <= ' ' || char > '~' {
			return "", fmt.Errorf("%w: a password of binary data",
				control.ErrNotSupported)
		}
	}

	return string(decoded), nil
}

// SetBootNotification sets the boot configuration of the station, which
// CitrineOS uses to answer its BootNotification.
func (t *Target) SetBootNotification(
	ctx context.Context,
	stationID string,
	answer control.BootNotification,
) error {
	body := map[string]any{"status": answer.Status.String()}
	if answer.Interval != nil {
		body["heartbeatInterval"] = *answer.Interval
	}

	query := url.Values{}
	query.Set(fieldTenantID, strconv.Itoa(t.cfg.TenantID))
	query.Set(fieldConnName, stationID)

	const path = "/commands/bootConfig"

	status, answerBody, err := t.rest(ctx, http.MethodPut, path, query, body)
	if err != nil {
		return err
	}

	if status == http.StatusNotFound {
		return fmt.Errorf("%w: %s: %s",
			control.ErrUnknownStation, stationID, answerBody)
	}

	return checkStatus(http.MethodPut, path, status, answerBody)
}

// ProvisionIDToken stores the id token as a CitrineOS authorization:
// status, cacheExpiryDateTime from expiryDate, and groupAuthorizationId
// from parentIdTag. The parent must be provisioned first.
func (t *Target) ProvisionIDToken(
	ctx context.Context,
	idTag ocpp16types.IdToken,
	info control.IDToken,
) error {
	set, err := t.authorizationColumns(ctx, info)
	if err != nil {
		return err
	}

	rowID, err := t.authorizationRowID(ctx, idTag.String())
	if err != nil {
		return err
	}

	if rowID != noID {
		return t.graphQL(ctx, updateAuthorization,
			map[string]any{varID: rowID, varObject: set}, nil)
	}

	set["idToken"] = idTag.String()
	set["idTokenType"] = idTokenType
	set["isPrepaid"] = false
	set[fieldTenantID] = t.cfg.TenantID
	set[fieldCreatedAt] = set[fieldUpdatedAt]

	return t.graphQL(ctx, insertAuthorization,
		map[string]any{varObject: set}, nil)
}

// SendCommand asks CitrineOS to send the action to the station through
// its OCPP 1.6 REST endpoint.
func (t *Target) SendCommand(
	ctx context.Context,
	stationID, action string,
	payload json.RawMessage,
) error {
	module, ok := commandModule(action)
	if !ok {
		return fmt.Errorf("%w: CitrineOS v2.1.0 has no OCPP 1.6 endpoint "+
			"for %s", control.ErrNotSupported, action)
	}

	path := "/ocpp/1.6/" + module + "/" + lowerFirst(action)
	query := url.Values{}
	query.Set("identifier", stationID)
	query.Set(fieldTenantID, strconv.Itoa(t.cfg.TenantID))

	status, answer, err := t.rest(ctx, http.MethodPost, path, query, payload)
	if err != nil {
		return err
	}

	err = checkStatus(http.MethodPost, path, status, answer)
	if err != nil {
		return err
	}

	return checkConfirmations(path, answer)
}

// authorizationColumns returns the columns that provisioning sets on an
// existing authorization.
func (t *Target) authorizationColumns(
	ctx context.Context,
	info control.IDToken,
) (map[string]any, error) {
	set := map[string]any{
		"status":               info.Status.String(),
		"cacheExpiryDateTime":  nil,
		"groupAuthorizationId": nil,
		fieldUpdatedAt:         t.timestamp(),
	}

	if info.ExpiryDate != nil {
		set["cacheExpiryDateTime"] = info.ExpiryDate.String()
	}

	if info.ParentIDTag == nil {
		return set, nil
	}

	parent := info.ParentIDTag.String()

	parentID, err := t.authorizationRowID(ctx, parent)
	if err != nil {
		return nil, err
	}

	if parentID == noID {
		return nil, fmt.Errorf("%w: parentIdTag %q is not provisioned",
			control.ErrCSMSRefused, parent)
	}

	set["groupAuthorizationId"] = parentID

	return set, nil
}

// ensureStation inserts the station unless CitrineOS knows it.
func (t *Target) ensureStation(ctx context.Context, stationID string) error {
	rowID, err := t.stationRowID(ctx, stationID)
	if err != nil || rowID != noID {
		return err
	}

	now := t.timestamp()
	object := map[string]any{
		fieldConnName:              stationID,
		"isOnline":                 false,
		"protocol":                 protocol,
		"use16StatusNotification0": true,
		fieldTenantID:              t.cfg.TenantID,
		fieldCreatedAt:             now,
		fieldUpdatedAt:             now,
	}

	return t.graphQL(ctx, insertStation, map[string]any{varObject: object}, nil)
}

// setSerialNumber stores the serial number of a station that CitrineOS knows.
func (t *Target) setSerialNumber(
	ctx context.Context,
	stationID string,
	serialNumber string,
) error {
	rowID, err := t.stationRowID(ctx, stationID)
	if err != nil {
		return err
	}

	return t.graphQL(ctx, updateStation, map[string]any{
		varID: rowID,
		varObject: map[string]any{
			"chargePointSerialNumber": serialNumber,
			fieldUpdatedAt:            t.timestamp(),
		},
	}, nil)
}

// setPassword stores the station's basic-auth password in CitrineOS.
func (t *Target) setPassword(
	ctx context.Context,
	stationID, password string,
) error {
	const path = "/commands/setStationPassword"

	query := url.Values{}
	query.Set(fieldTenantID, strconv.Itoa(t.cfg.TenantID))

	body := map[string]any{
		fieldConnName:  stationID,
		"password":     password,
		"setOnCharger": true,
	}

	status, answer, err := t.rest(ctx, http.MethodPost, path, query, body)
	if err != nil {
		return err
	}

	err = checkStatus(http.MethodPost, path, status, answer)
	if err != nil {
		return err
	}

	var result confirmation

	if json.Unmarshal(answer, &result) != nil || !result.Success {
		return fmt.Errorf("%w: POST %s: %s",
			control.ErrCSMSRefused, path, answer)
	}

	return nil
}

// confirmation is one item of the answer of a CitrineOS message
// endpoint.
type confirmation struct {
	Payload any  `json:"payload"`
	Success bool `json:"success"`
}

// checkConfirmations fails unless every confirmation in answer is a
// success.
func checkConfirmations(path string, answer []byte) error {
	var confirmations []confirmation

	err := json.Unmarshal(answer, &confirmations)
	if err != nil {
		return fmt.Errorf("%w: POST %s: unreadable answer: %w",
			control.ErrCSMSRefused, path, err)
	}

	for _, item := range confirmations {
		if !item.Success {
			return fmt.Errorf("%w: POST %s: %s",
				control.ErrCSMSRefused, path, answer)
		}
	}

	return nil
}

// checkStatus fails unless status is a 2xx status.
func checkStatus(method, path string, status int, answer []byte) error {
	if status >= http.StatusOK && status < http.StatusMultipleChoices {
		return nil
	}

	return fmt.Errorf("%w: %s %s: HTTP %d: %s",
		control.ErrCSMSRefused, method, path, status, answer)
}

func (t *Target) timestamp() string {
	return t.now().UTC().Format(time.RFC3339Nano)
}

func lowerFirst(text string) string {
	first, size := utf8.DecodeRuneInString(text)

	return string(unicode.ToLower(first)) + text[size:]
}

// rest sends a REST request with the bearer token. It gets a new token
// once when CitrineOS answers 401.
func (t *Target) rest(
	ctx context.Context,
	method, path string,
	query url.Values,
	body any,
) (int, []byte, error) {
	encoded, err := json.Marshal(body)
	if err != nil {
		return noStatus, nil, fmt.Errorf("citrineos: encode body: %w", err)
	}

	target := t.cfg.APIURL + path + "?" + query.Encode()

	status, answer, err := t.restOnce(
		ctx,
		method,
		target,
		encoded,
		t.cachedToken,
	)
	if err != nil || status != http.StatusUnauthorized {
		return status, answer, err
	}

	return t.restOnce(ctx, method, target, encoded, t.newToken)
}

func (t *Target) restOnce(
	ctx context.Context,
	method, target string,
	body []byte,
	token func(context.Context) (string, error),
) (int, []byte, error) {
	bearer, err := token(ctx)
	if err != nil {
		return noStatus, nil, err
	}

	return t.do(ctx, method, target, body,
		map[string]string{"Authorization": "Bearer " + bearer})
}

// cachedToken returns the cached REST token, or a new one when there is
// none.
func (t *Target) cachedToken(ctx context.Context) (string, error) {
	t.mu.Lock()
	token := t.token
	t.mu.Unlock()

	if token != "" {
		return token, nil
	}

	return t.newToken(ctx)
}

type tokenAnswer struct {
	AccessToken string `json:"accessToken"`
}

func decodeToken(answer []byte, token *tokenAnswer) bool {
	return json.Unmarshal(answer, token) == nil && token.AccessToken != ""
}

// newToken asks CitrineOS for a REST token with the admin role and
// caches it.
func (t *Target) newToken(ctx context.Context) (string, error) {
	body, err := json.Marshal(map[string]any{
		"roles":       []string{adminRole},
		fieldTenantID: t.cfg.TenantID,
	})
	if err != nil {
		return "", fmt.Errorf("citrineos: encode token request: %w", err)
	}

	const path = "/dev/token"

	status, answer, err := t.do(ctx, http.MethodPost, t.cfg.APIURL+path,
		body, nil)
	if err != nil {
		return "", err
	}

	var token tokenAnswer

	err = checkStatus(http.MethodPost, path, status, answer)
	if err == nil && !decodeToken(answer, &token) {
		err = fmt.Errorf("%w: POST %s: unreadable answer: %s",
			control.ErrCSMSRefused, path, answer)
	}

	if err != nil {
		return "", err
	}

	t.mu.Lock()
	t.token = token.AccessToken
	t.mu.Unlock()

	return token.AccessToken, nil
}

// do sends one HTTP request with a JSON body and returns the status and
// the answer body.
func (t *Target) do(
	ctx context.Context,
	method, target string,
	body []byte,
	headers map[string]string,
) (int, []byte, error) {
	req, err := http.NewRequestWithContext(
		ctx, method, target, bytes.NewReader(body))
	if err != nil {
		return noStatus, nil, fmt.Errorf("citrineos: build request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	for name, value := range headers {
		req.Header.Set(name, value)
	}

	resp, err := t.client.Do(req)
	if err != nil {
		return noStatus, nil, fmt.Errorf("%w: %s %s: %w",
			control.ErrCSMSUnavailable, method, req.URL.Path, err)
	}

	answer, err := io.ReadAll(resp.Body)
	closeErr := resp.Body.Close()

	err = errors.Join(err, closeErr)
	if err != nil {
		return noStatus, nil, fmt.Errorf("%w: %s %s: read answer: %w",
			control.ErrCSMSUnavailable, method, req.URL.Path, err)
	}

	return resp.StatusCode, answer, nil
}

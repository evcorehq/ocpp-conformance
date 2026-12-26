package citrineosv1

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/evcorehq/octane-adapters/control"
)

// tenant is the only tenant of CitrineOS v1.5.1.
const tenant = "1"

// quote starts and ends a text in SQL. A text holds it twice.
const quote = "'"

// The names of fields that more than one request has.
const (
	fieldName          = "name"
	fieldSetOnCharger  = "setOnCharger"
	fieldStationID     = "stationId"
	fieldStatus        = "status"
	defaultIDTokenType = "Central"
)

// Config holds the addresses of CitrineOS.
type Config struct {
	// HTTPClient sends the requests.
	HTTPClient *http.Client
	// APIURL is the REST API, for example http://citrine:8080.
	APIURL string
	// SchemaURL is the schema API of Hasura, for example
	// http://graphql-engine:8080/v2/query.
	SchemaURL string
}

// Target implements [control.Target] for CitrineOS v1.5.1.
type Target struct {
	// The operations of OCPP 2.1.
	control.Unsupported

	cfg Config
}

var _ control.Target = (*Target)(nil)

// New returns a [Target] for cfg.
func New(cfg Config) *Target {
	return &Target{Unsupported: control.Unsupported{}, cfg: cfg}
}

// RegisterStation creates the charging station, and stores its password and
// its organizationName in the device model.
func (t *Target) RegisterStation(
	ctx context.Context,
	stationID string,
	station control.Station,
) error {
	if station.OCPPVersion != control.Version201 {
		return notSupported("OCPP " + station.OCPPVersion)
	}

	err := t.insertStation(ctx, stationID)
	if err != nil {
		return err
	}

	if station.OrganizationName != "" {
		err = t.setOrganization(ctx, stationID, station.OrganizationName)
		if err != nil {
			return err
		}
	}

	if station.BasicAuthPassword == nil {
		return nil
	}

	return t.confirmed(ctx, "/data/configuration/password", nil,
		map[string]any{
			fieldStationID:    stationID,
			"password":        *station.BasicAuthPassword,
			fieldSetOnCharger: true,
		})
}

// SetBootNotification sets the boot configuration of the station. CitrineOS
// sends its status and interval in the next BootNotificationResponse.
//
// CitrineOS does not ask a pending station for its base report then. It would
// do that by default, and v1.5.1 refuses every CALL of a station that has not
// answered a CALL of CitrineOS yet.
func (t *Target) SetBootNotification(
	ctx context.Context,
	stationID string,
	answer control.BootNotification,
) error {
	config := map[string]any{
		fieldStatus:              answer.Status.String(),
		"getBaseReportOnPending": false,
	}
	if answer.Interval != nil {
		config["heartbeatInterval"] = *answer.Interval
		config["bootRetryInterval"] = *answer.Interval
	}

	_, err := t.send(ctx, http.MethodPut, t.cfg.APIURL+
		"/data/configuration/boot", url.Values{fieldStationID: {stationID}},
		config)

	return err
}

// idTokenType is the IdTokenType of OCPP 2.0.1.
type idTokenType struct {
	IDToken string `json:"idToken"`
	Type    string `json:"type"`
}

// ProvisionIDToken stores the id token as a CitrineOS authorization.
func (t *Target) ProvisionIDToken(
	ctx context.Context,
	idToken string,
	token control.IDToken,
) error {
	if token.Account != nil {
		return notSupported("the account of a driver")
	}

	key := idTokenType{idToken, cmp.Or(token.Type, defaultIDTokenType)}
	info := map[string]any{fieldStatus: token.Status}

	if token.ExpiryDate != nil {
		info["cacheExpiryDateTime"] = token.ExpiryDate.String()
	}

	if token.GroupID != "" {
		info["groupIdToken"] = idTokenType{token.GroupID, key.Type}
	}

	_, err := t.send(ctx, http.MethodPut, t.cfg.APIURL+
		"/data/evdriver/authorization",
		url.Values{"idToken": {key.IDToken}, "type": {key.Type}},
		map[string]any{"idToken": key, "idTokenInfo": info})

	return err
}

// SendCommand asks CitrineOS to send the action to the station.
func (t *Target) SendCommand(
	ctx context.Context,
	stationID, action string,
	payload json.RawMessage,
) error {
	module, ok := commandModule(action)
	if !ok {
		return notSupported(action)
	}

	return t.confirmed(ctx, "/ocpp/"+module+"/"+lowerFirst(action),
		url.Values{"identifier": {stationID}, "tenantId": {tenant}}, payload)
}

// insertStation adds the station to the database unless it is there. It also
// removes the events that the station reported before: CitrineOS v1.5.1 refuses
// an eventId that it has seen, and a station that restarts counts from 1 again.
func (t *Target) insertStation(ctx context.Context, stationID string) error {
	name := quote + strings.ReplaceAll(stationID, quote, quote+quote) + quote
	statements := `INSERT INTO "ChargingStations" ` +
		`("id", "isOnline", "createdAt", "updatedAt") VALUES (` +
		name + `, false, now(), now()) ON CONFLICT DO NOTHING; ` +
		`DELETE FROM "EventData" WHERE "stationId" = ` + name

	_, err := t.send(ctx, http.MethodPost, t.cfg.SchemaURL, nil,
		map[string]any{
			"type": "run_sql",
			"args": map[string]any{"source": "default", "sql": statements},
		})

	return err
}

// setOrganization stores the variable OrganizationName of the SecurityCtrlr.
// CitrineOS signs a certificate of the station only when both names are equal.
func (t *Target) setOrganization(
	ctx context.Context, stationID, organization string,
) error {
	_, err := t.send(ctx, http.MethodPut, t.cfg.APIURL+
		"/data/monitoring/variableAttribute",
		url.Values{fieldStationID: {stationID}, fieldSetOnCharger: {"true"}},
		map[string]any{
			"component":         map[string]any{fieldName: "SecurityCtrlr"},
			"variable":          map[string]any{fieldName: "OrganizationName"},
			"variableAttribute": []any{map[string]any{"value": organization}},
		})

	return err
}

// confirmation is the answer of an endpoint that sends an OCPP message or
// stores a password.
type confirmation struct {
	Success bool `json:"success"`
}

// confirmed sends a POST request, and fails unless CitrineOS confirms it.
func (t *Target) confirmed(
	ctx context.Context, path string, query url.Values, body any,
) error {
	answer, err := t.send(
		ctx, http.MethodPost, t.cfg.APIURL+path, query, body)
	if err != nil {
		return err
	}

	var result confirmation

	if json.Unmarshal(answer, &result) != nil || !result.Success {
		return fmt.Errorf("%w: %s: %s", control.ErrCSMSRefused, path, answer)
	}

	return nil
}

// send sends a request with a JSON body, and returns the body of the answer. It
// fails unless the answer has a 2xx status.
func (t *Target) send(
	ctx context.Context,
	method, address string,
	query url.Values,
	body any,
) ([]byte, error) {
	encoded, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("citrineosv1: encode body: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx, method, address, bytes.NewReader(encoded))
	if err != nil {
		return nil, fmt.Errorf("citrineosv1: build request: %w", err)
	}

	req.URL.RawQuery = query.Encode()
	req.Header.Set("Content-Type", "application/json")

	resp, err := t.cfg.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", control.ErrCSMSUnavailable, err)
	}

	answer, err := io.ReadAll(resp.Body)

	err = errors.Join(err, resp.Body.Close())
	if err != nil {
		return nil, fmt.Errorf("%w: read answer: %w",
			control.ErrCSMSUnavailable, err)
	}

	if resp.StatusCode < http.StatusOK ||
		resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("%w: %s %s: HTTP %d: %s", control.ErrCSMSRefused,
			method, req.URL.Path, resp.StatusCode, answer)
	}

	return answer, nil
}

// notSupported is the error for what CitrineOS v1.5.1 has no API for.
func notSupported(what string) error {
	return fmt.Errorf("%w: CitrineOS v1.5.1 has no API for %s",
		control.ErrNotSupported, what)
}

func lowerFirst(text string) string {
	first, size := utf8.DecodeRuneInString(text)

	return string(unicode.ToLower(first)) + text[size:]
}

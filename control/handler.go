package control

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/evcorehq/ocpp16types"
)

// maxBodyBytes caps a request body at 1 MiB. Every OCPP 1.6 payload is far
// smaller; SendLocalList with a long list is the biggest.
const maxBodyBytes = 1 << 20

// Error codes of the control contract.
const (
	codeInvalidRequest = "invalid_request"
	codeUnauthorized   = "unauthorized"
	codeUnknownStation = "unknown_station"
	codeNotSupported   = "not_supported"
	codeCSMSRefused    = "csms_refused"
	codeUnavailable    = "csms_unavailable"
)

// Path parameters.
const (
	paramStationID = "stationId"
	paramIDTag     = "idTag"
	paramAction    = "action"
)

const (
	// tokensEqual is what subtle.ConstantTimeCompare returns for equal
	// tokens.
	tokensEqual = 1
	// minInterval is the lowest BootNotification interval, in seconds.
	minInterval = 0
)

// errConcurrentTx is the answer to a token status of ConcurrentTx.
var errConcurrentTx = errors.New(
	"status: ConcurrentTx is not a stored token status")

// supportedVersion is the only OCPP version of the contract, version 1.
const supportedVersion = "1.6"

// NewHandler returns a handler that serves the control contract, version
// 1, with target. When token is not empty, every request must carry the
// header "Authorization: Bearer <token>"; a request without it gets
// 401 unauthorized.
func NewHandler(target Target, token string) http.Handler {
	contract := &handler{target: target}
	mux := http.NewServeMux()
	mux.HandleFunc(
		"PUT /v1/stations/{stationId}",
		contract.registerStation,
	)
	mux.HandleFunc(
		"PUT /v1/stations/{stationId}/boot-notification",
		contract.setBootNotification,
	)
	mux.HandleFunc(
		"PUT /v1/id-tokens/{idTag}",
		contract.provisionIDToken,
	)
	mux.HandleFunc(
		"POST /v1/stations/{stationId}/commands/{action}",
		contract.sendCommand,
	)

	if token == "" {
		return mux
	}

	return requireToken(mux, token)
}

// requireToken answers 401 to every request without the bearer token.
func requireToken(next http.Handler, token string) http.Handler {
	want := []byte("Bearer " + token)

	return http.HandlerFunc(
		func(writer http.ResponseWriter, req *http.Request) {
			got := []byte(req.Header.Get("Authorization"))
			if subtle.ConstantTimeCompare(got, want) != tokensEqual {
				writeError(writer, http.StatusUnauthorized,
					codeUnauthorized, "missing or wrong bearer token")

				return
			}

			next.ServeHTTP(writer, req)
		},
	)
}

type handler struct {
	target Target
}

// The security profiles (OCPP 1.6 Security Whitepaper section 2.1). 0 means
// none.
const (
	minSecurityProfile = 0
	maxSecurityProfile = 3
)

type registerStationBody struct {
	BasicAuthPassword *string `json:"basicAuthPassword"`
	OCPPVersion       string  `json:"ocppVersion"`
	SerialNumber      string  `json:"serialNumber"`
	OrganizationName  string  `json:"organizationName"`
	SecurityProfile   int     `json:"securityProfile"`
}

func (h *handler) registerStation(
	writer http.ResponseWriter,
	req *http.Request,
) {
	var body registerStationBody
	if !readJSON(writer, req, &body) {
		return
	}

	if body.OCPPVersion != supportedVersion {
		writeError(writer, http.StatusNotImplemented, codeNotSupported,
			fmt.Sprintf("ocppVersion %q: this adapter supports only %s",
				body.OCPPVersion, supportedVersion))

		return
	}

	if body.SecurityProfile < minSecurityProfile ||
		body.SecurityProfile > maxSecurityProfile {
		writeError(writer, http.StatusBadRequest, codeInvalidRequest,
			fmt.Sprintf("securityProfile %d: want %d to %d",
				body.SecurityProfile, minSecurityProfile, maxSecurityProfile))

		return
	}

	station := Station{
		SecurityProfile:   body.SecurityProfile,
		BasicAuthPassword: body.BasicAuthPassword,
		SerialNumber:      body.SerialNumber,
		OrganizationName:  body.OrganizationName,
	}
	err := h.target.RegisterStation(
		req.Context(), req.PathValue(paramStationID), station)
	writeResult(writer, http.StatusNoContent, err)
}

type bootNotificationBody struct {
	Status   string `json:"status"`
	Interval *int   `json:"interval"`
}

func (h *handler) setBootNotification(
	writer http.ResponseWriter,
	req *http.Request,
) {
	var body bootNotificationBody
	if !readJSON(writer, req, &body) {
		return
	}

	status, err := ocpp16types.ParseRegistrationStatus(body.Status)
	if err != nil {
		writeError(writer, http.StatusBadRequest, codeInvalidRequest,
			"status: "+err.Error())

		return
	}

	if body.Interval != nil && *body.Interval < minInterval {
		writeError(writer, http.StatusBadRequest, codeInvalidRequest,
			"interval: must not be negative")

		return
	}

	answer := BootNotification{Status: status, Interval: body.Interval}
	err = h.target.SetBootNotification(
		req.Context(), req.PathValue(paramStationID), answer)
	writeResult(writer, http.StatusNoContent, err)
}

type idTokenBody struct {
	Status      string  `json:"status"`
	ExpiryDate  *string `json:"expiryDate"`
	ParentIDTag *string `json:"parentIdTag"`
}

func (h *handler) provisionIDToken(
	writer http.ResponseWriter,
	req *http.Request,
) {
	idTag, err := parseIDToken(req.PathValue(paramIDTag))
	if err != nil {
		writeError(writer, http.StatusBadRequest, codeInvalidRequest,
			"idTag: "+err.Error())

		return
	}

	var body idTokenBody
	if !readJSON(writer, req, &body) {
		return
	}

	info, err := parseIDTokenBody(body)
	if err != nil {
		writeError(writer, http.StatusBadRequest, codeInvalidRequest,
			err.Error())

		return
	}

	err = h.target.ProvisionIDToken(req.Context(), idTag, info)
	writeResult(writer, http.StatusNoContent, err)
}

// parseIDTokenBody checks the body of "provision an id token".
func parseIDTokenBody(body idTokenBody) (IDToken, error) {
	status, err := ocpp16types.ParseAuthorizationStatus(body.Status)
	if err != nil {
		return IDToken{}, fmt.Errorf("status: %w", err)
	}

	// ConcurrentTx comes from a running transaction, not from token
	// data, so the contract leaves it out (Octane ADR 0021).
	if status == ocpp16types.AuthorizationStatusConcurrentTx {
		return IDToken{}, errConcurrentTx
	}

	expiry, err := parseExpiryDate(body.ExpiryDate)
	if err != nil {
		return IDToken{}, err
	}

	parent, err := parseParentIDTag(body.ParentIDTag)
	if err != nil {
		return IDToken{}, err
	}

	return IDToken{Status: status, ExpiryDate: expiry, ParentIDTag: parent}, nil
}

func parseExpiryDate(value *string) (*ocpp16types.DateTime, error) {
	if value == nil {
		return nil, nil //nolint:nilnil // no expiry date is not an error
	}

	expiry, err := ocpp16types.NewDateTime(*value)
	if err != nil {
		return nil, fmt.Errorf("expiryDate: %w", err)
	}

	return &expiry, nil
}

func parseParentIDTag(value *string) (*ocpp16types.IdToken, error) {
	if value == nil {
		return nil, nil //nolint:nilnil // no parent is not an error
	}

	parent, err := parseIDToken(*value)
	if err != nil {
		return nil, fmt.Errorf("parentIdTag: %w", err)
	}

	return &parent, nil
}

func (h *handler) sendCommand(writer http.ResponseWriter, req *http.Request) {
	action := req.PathValue(paramAction)
	if !isCentralSystemAction(action) {
		writeError(writer, http.StatusBadRequest, codeInvalidRequest,
			fmt.Sprintf("action %q: not an OCPP 1.6 action that a Central "+
				"System sends", action))

		return
	}

	payload, ok := readObject(writer, req)
	if !ok {
		return
	}

	err := h.target.SendCommand(
		req.Context(), req.PathValue(paramStationID), action, payload)
	writeResult(writer, http.StatusAccepted, err)
}

func parseIDToken(value string) (ocpp16types.IdToken, error) {
	text, err := ocpp16types.NewCiString20Type(value)
	if err != nil {
		return ocpp16types.IdToken{}, err
	}

	return ocpp16types.NewIdToken(text), nil
}

// readObject reads a request body that must be one JSON object, of any
// shape. On failure it writes the 400 answer and returns false.
func readObject(
	writer http.ResponseWriter,
	req *http.Request,
) (json.RawMessage, bool) {
	body, err := io.ReadAll(http.MaxBytesReader(writer, req.Body, maxBodyBytes))

	var object map[string]json.RawMessage
	if err == nil {
		err = json.Unmarshal(body, &object)
	}

	if err == nil && object == nil {
		err = errNotObject
	}

	if err != nil {
		writeError(writer, http.StatusBadRequest, codeInvalidRequest,
			"body: "+err.Error())

		return nil, false
	}

	return body, true
}

// errTrailingData is the answer to a body with more than one JSON value.
var errTrailingData = errors.New("unexpected data after the JSON value")

// errNotObject is the answer to a command body that is JSON null.
var errNotObject = errors.New("must be a JSON object")

// readJSON decodes the request body into dst and refuses fields that
// dst does not define. On failure it writes the 400 answer and returns
// false.
func readJSON(writer http.ResponseWriter, req *http.Request, dst any) bool {
	decoder := json.NewDecoder(
		http.MaxBytesReader(writer, req.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()

	err := decoder.Decode(dst)
	if err == nil && decoder.More() {
		err = errTrailingData
	}

	if err != nil {
		writeError(writer, http.StatusBadRequest, codeInvalidRequest,
			"body: "+err.Error())

		return false
	}

	return true
}

// writeResult writes the success status, or the error answer that err
// asks for.
func writeResult(writer http.ResponseWriter, success int, err error) {
	switch {
	case err == nil:
		writer.WriteHeader(success)
	case errors.Is(err, ErrUnknownStation):
		writeError(writer, http.StatusNotFound, codeUnknownStation, err.Error())
	case errors.Is(err, ErrCSMSUnavailable):
		writeError(writer, http.StatusServiceUnavailable, codeUnavailable,
			err.Error())
	case errors.Is(err, ErrNotSupported):
		writeError(writer, http.StatusNotImplemented, codeNotSupported,
			err.Error())
	default:
		writeError(writer, http.StatusBadGateway, codeCSMSRefused, err.Error())
	}
}

type errorBody struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func writeError(writer http.ResponseWriter, status int, code, msg string) {
	//nolint:errchkjson // errorBody holds only strings: Marshal cannot fail
	answer, _ := json.Marshal(errorBody{Error: code, Message: msg})

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_, _ = writer.Write(answer)
}

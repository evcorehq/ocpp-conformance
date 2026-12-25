package control

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/evcorehq/ocpp16types"
	"github.com/evcorehq/ocpp21types"
)

var (
	// errConcurrentTx is the answer to a token status of ConcurrentTx. It
	// comes from a running transaction, not from token data, so the contract
	// leaves it out (Octane ADR 0021).
	errConcurrentTx = errors.New(
		"status: ConcurrentTx is not a stored token status")
	// errOtherVersion is the answer to a token with fields of both versions.
	errOtherVersion = errors.New(
		"parentIdTag is a field of OCPP 1.6; type, groupId and account " +
			"of OCPP 2.x")
)

type idTokenBody struct {
	Status      string  `json:"status"`
	ExpiryDate  *string `json:"expiryDate"`
	ParentIDTag *string `json:"parentIdTag"`
	Type        *string `json:"type"`
	GroupID     *string `json:"groupId"`
	// Account is a JSON object of OCPP 2.1.
	Account map[string]json.RawMessage `json:"account"`
}

func (h *handler) provisionIDToken(
	writer http.ResponseWriter,
	req *http.Request,
) {
	var body idTokenBody
	if !readJSON(writer, req, &body) {
		return
	}

	idToken := req.PathValue(paramIDTag)

	token, err := parseIDTokenBody(idToken, body)
	if err != nil {
		writeError(writer, http.StatusBadRequest, codeInvalidRequest,
			err.Error())

		return
	}

	err = h.target.ProvisionIDToken(req.Context(), idToken, token)
	writeResult(writer, http.StatusNoContent, err)
}

// parseIDTokenBody checks the request "provision an id token". The type says
// that the rules are the ones of OCPP 2.x.
func parseIDTokenBody(idToken string, body idTokenBody) (IDToken, error) {
	expiry, err := parseExpiryDate(body.ExpiryDate)
	if err != nil {
		return IDToken{}, err
	}

	token := IDToken{
		Status: body.Status, ExpiryDate: expiry, Type: "", GroupID: "",
		Account: nil,
	}

	if body.Type != nil {
		return typedIDToken(idToken, *body.Type, body, token)
	}

	if body.GroupID != nil || body.Account != nil {
		return IDToken{}, errOtherVersion
	}

	return plainIDToken(idToken, body.ParentIDTag, token)
}

// plainIDToken checks an id token against the rules of OCPP 1.6.
func plainIDToken(
	idToken string,
	parent *string,
	token IDToken,
) (IDToken, error) {
	_, err := ocpp16types.NewCiString20Type(idToken)
	if err != nil {
		return IDToken{}, fmt.Errorf("idTag: %w", err)
	}

	status, err := ocpp16types.ParseAuthorizationStatus(token.Status)
	if err != nil {
		return IDToken{}, fmt.Errorf("status: %w", err)
	}

	if status == ocpp16types.AuthorizationStatusConcurrentTx {
		return IDToken{}, errConcurrentTx
	}

	if parent == nil {
		return token, nil
	}

	_, err = ocpp16types.NewCiString20Type(*parent)
	if err != nil {
		return IDToken{}, fmt.Errorf("parentIdTag: %w", err)
	}

	token.GroupID = *parent

	return token, nil
}

// typedIDToken checks an id token against the rules of OCPP 2.1. The contract
// does not name the version of a token, and OCPP 2.1 allows all that OCPP 2.0.1
// does: it has longer identifiers, and a type is any text.
func typedIDToken(
	idToken, kind string,
	body idTokenBody,
	token IDToken,
) (IDToken, error) {
	if body.ParentIDTag != nil {
		return IDToken{}, errOtherVersion
	}

	err := checkIdentifier(idToken, kind)
	if err != nil {
		return IDToken{}, err
	}

	status, err := ocpp21types.ParseAuthorizationStatusEnumType(token.Status)
	if err != nil {
		return IDToken{}, fmt.Errorf("status: %w", err)
	}

	if status == ocpp21types.AuthorizationStatusEnumTypeConcurrentTx {
		return IDToken{}, errConcurrentTx
	}

	token.Type = kind

	if body.Account != nil {
		//nolint:errchkjson // it was JSON a moment ago
		token.Account, _ = json.Marshal(body.Account)
	}

	if body.GroupID == nil {
		return token, nil
	}

	_, err = ocpp21types.NewIdentifierString255(*body.GroupID)
	if err != nil {
		return IDToken{}, fmt.Errorf("groupId: %w", err)
	}

	token.GroupID = *body.GroupID

	return token, nil
}

// checkIdentifier checks the identifier of an OCPP 2.x id token and its type.
func checkIdentifier(idToken, kind string) error {
	_, err := ocpp21types.NewIdentifierString255(idToken)
	if err != nil {
		return fmt.Errorf("idTag: %w", err)
	}

	_, err = ocpp21types.NewString20(kind)
	if err != nil {
		return fmt.Errorf("type: %w", err)
	}

	return nil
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

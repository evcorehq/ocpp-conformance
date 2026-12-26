package citrineos

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/evcorehq/ocpp-conformance/control"
)

// The GraphQL requests. Hasura names the root fields after the tables.
const (
	selectStation = `query ($name: String!, $tenant: Int!) {
  rows: ChargingStations(where: {
    ocppConnectionName: {_eq: $name}, tenantId: {_eq: $tenant}
  }) { id }
}`
	insertStation = `mutation ($object: ChargingStations_insert_input!) {
  insert_ChargingStations_one(object: $object) { id }
}`
	updateStation = `mutation (
  $id: Int!, $object: ChargingStations_set_input!
) {
  update_ChargingStations_by_pk(pk_columns: {id: $id}, _set: $object) { id }
}`
	selectAuthorization = `query ($idToken: citext!, $tenant: Int!) {
  rows: Authorizations(where: {
    idToken: {_eq: $idToken}, tenantId: {_eq: $tenant}
  }) { id }
}`
	insertAuthorization = `mutation ($object: Authorizations_insert_input!) {
  insert_Authorizations_one(object: $object) { id }
}`
	updateAuthorization = `mutation (
  $id: Int!, $object: Authorizations_set_input!
) {
  update_Authorizations_by_pk(pk_columns: {id: $id}, _set: $object) { id }
}`
)

type graphQLError struct {
	Message string `json:"message"`
}

type graphQLAnswer struct {
	Data   json.RawMessage `json:"data"`
	Errors []graphQLError  `json:"errors"`
}

type row struct {
	ID int `json:"id"`
}

// rows is the data of selectStation and selectAuthorization: the query
// names its root field "rows".
type rows struct {
	Rows []row `json:"rows"`
}

// stationRowID returns the CitrineOS id of the station, or noID when
// CitrineOS does not know it.
func (t *Target) stationRowID(ctx context.Context, name string) (int, error) {
	return t.firstRowID(ctx, selectStation,
		map[string]any{varName: name, "tenant": t.cfg.TenantID})
}

// authorizationRowID returns the CitrineOS id of the authorization for
// the id token, or noID when there is none.
func (t *Target) authorizationRowID(
	ctx context.Context,
	idToken string,
) (int, error) {
	return t.firstRowID(ctx, selectAuthorization,
		map[string]any{"idToken": idToken, "tenant": t.cfg.TenantID})
}

func (t *Target) firstRowID(
	ctx context.Context,
	query string,
	variables map[string]any,
) (int, error) {
	var data rows

	err := t.graphQL(ctx, query, variables, &data)
	if err != nil {
		return noID, err
	}

	for _, found := range data.Rows {
		return found.ID, nil
	}

	return noID, nil
}

// graphQL sends one GraphQL request and decodes its data into out when
// out is not nil.
func (t *Target) graphQL(
	ctx context.Context,
	query string,
	variables map[string]any,
	out any,
) error {
	body, err := json.Marshal(
		map[string]any{"query": query, "variables": variables})
	if err != nil {
		return fmt.Errorf("citrineos: encode GraphQL request: %w", err)
	}

	headers := map[string]string{}
	if t.cfg.GraphQLAdminSecret != "" {
		headers["x-hasura-admin-secret"] = t.cfg.GraphQLAdminSecret
	}

	status, answer, err := t.do(
		ctx, http.MethodPost, t.cfg.GraphQLURL, body, headers)
	if err != nil {
		return err
	}

	data, err := graphQLData(status, answer)
	if err != nil || out == nil {
		return err
	}

	err = json.Unmarshal(data, out)
	if err != nil {
		return fmt.Errorf("%w: GraphQL: unreadable data: %w",
			control.ErrCSMSRefused, err)
	}

	return nil
}

// graphQLData returns the data of a GraphQL answer, or the error it
// carries.
func graphQLData(status int, answer []byte) (json.RawMessage, error) {
	var decoded graphQLAnswer

	if status != http.StatusOK || json.Unmarshal(answer, &decoded) != nil {
		return nil, fmt.Errorf("%w: GraphQL: HTTP %d: %s",
			control.ErrCSMSRefused, status, answer)
	}

	for _, failure := range decoded.Errors {
		return nil, fmt.Errorf("%w: GraphQL: %s",
			control.ErrCSMSRefused, failure.Message)
	}

	return decoded.Data, nil
}

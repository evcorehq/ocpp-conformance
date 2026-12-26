// Package citrineos implements the Octane control contract for CitrineOS
// v2.1.0, through CitrineOS's public APIs only. CitrineOS code is never
// changed.
//
// [Target] implements [github.com/evcorehq/ocpp-conformance/control.Target]:
//
//   - Register a station: GraphQL ChargingStations, read by
//     ocppConnectionName, insert when absent, with the protocol of its
//     OCPP version. A basicAuthPassword goes
//     to REST POST /commands/setStationPassword with setOnCharger true,
//     and a serialNumber to chargePointSerialNumber. The organizationName of
//     an OCPP 2.x station goes to REST PUT /commands/provisionStationVariables.
//   - Set the BootNotification answer: REST
//     PUT /commands/bootConfig?tenantId=&ocppConnectionName=.
//   - Provision an id token: GraphQL Authorizations, read by idToken,
//     then insert or update.
//   - Ask the CSMS to send a command: REST
//     POST /ocpp/<version>/<module>/<action>?identifier=&tenantId=, with
//     the OCPP version that the station was registered with.
//
// The REST API needs a bearer token. CitrineOS v2.1.0 in its default
// auth mode, localDev, mints one at POST /dev/token; [Target] asks for a
// token with the admin role and caches it. The GraphQL API is the Hasura
// engine that ships with CitrineOS, the same data API the CitrineOS
// operator UI uses.
//
// CitrineOS v2.1.0 has no OCPP 1.6 REST endpoint for ReserveNow and
// CancelReservation. [Target.SendCommand] returns
// [github.com/evcorehq/ocpp-conformance/control.ErrNotSupported] for them,
// so the control contract answers 501 not_supported. The same holds for the
// operations of OCPP 2.1 without an API: limit a transaction, provide charging
// profiles, pay, scan a QR code, and the account of a driver. A transport error
// (connection refused, timeout) is
// [github.com/evcorehq/ocpp-conformance/control.ErrCSMSUnavailable].
package citrineos

// Package control serves the Octane control contract, version 1.
//
// The control contract lets a test tool ask a Central System (CSMS) to do
// what an operator does: register a station, set the BootNotification
// answer, provision an id token, and send a command to a station. Octane
// defines the contract in its ADR 0021, and
// the operations of OCPP 2.1 in its ADR 0031. The verdict of a test never comes
// from this contract; it comes from the OCPP-J wire.
//
// A control adapter is a program that serves the contract for one CSMS.
// [NewHandler] turns a [Target], the CSMS-specific part, into an
// [net/http.Handler] that serves the contract:
//
//   - Register a station:
//     PUT /v1/stations/{stationId}, answer 204.
//   - Set the BootNotification answer:
//     PUT /v1/stations/{stationId}/boot-notification, answer 204.
//   - Provision an id token:
//     PUT /v1/id-tokens/{idTag}, answer 204.
//   - Ask the CSMS to send a command:
//     POST /v1/stations/{stationId}/commands/{action}, answer 202.
//   - Limit the transaction of a station (OCPP 2.1):
//     PUT /v1/stations/{stationId}/transaction-limit, answer 204.
//   - Provide charging profiles, or not (OCPP 2.1):
//     PUT /v1/stations/{stationId}/charging-profiles, answer 204.
//   - Pay at a stand-alone terminal (OCPP 2.1):
//     POST /v1/stations/{stationId}/payments, answer 202.
//   - Scan the QR code of a station (OCPP 2.1):
//     POST /v1/stations/{stationId}/qr-code-scans, answer 202.
//
// A station speaks OCPP 1.6, OCPP 2.0.1 or OCPP 2.1: ocppVersion in the
// request that registers it says which. The handler checks every request
// against the OCPP rules before it calls the [Target], with the types of
// github.com/evcorehq/ocpp16types and github.com/evcorehq/ocpp21types. An id
// token with a type is one of OCPP 2.x; one without is of OCPP 1.6.
// An error answer has the JSON body
// {"error": "<code>", "message": "<text>"}.
// A [Target] reports why it failed with the sentinel errors of this package:
// [ErrUnknownStation], [ErrNotSupported], [ErrCSMSRefused] and
// [ErrCSMSUnavailable]. A request body with a field the contract does not
// define gets 400 invalid_request.
package control

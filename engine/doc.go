// Package engine is the [control.Target] for the evcore OCPP engine: the
// core (github.com/evcorehq/ocpp) with the reference CSMS
// (github.com/evcorehq/reference-csms) as its CSMS.
//
// The engine carries no code that exists only for tests. Every operation
// goes through a public API:
//
//   - Provision an id token: the token API of the reference CSMS,
//     PUT /tokens/{id} with the authorization status. The reference CSMS
//     answers the engine's Decider calls from that table. The token API
//     stores a status only, so a request that sets expiryDate or
//     parentIdTag gets [control.ErrNotSupported].
//   - Send a command: the operator commands of the reference CSMS,
//     POST /stations/{id}/commands/{action} with the request payload,
//     which it passes to the engine's 1.6 Command API. The reference CSMS
//     answers only with the station's answer, so [Target.SendCommand]
//     waits a short time for an early refusal and otherwise lets the
//     request finish in the background. An unknown action is
//     [control.ErrNotSupported]; an unknown route, which means a wrong URL
//     or an older reference CSMS, is [control.ErrCSMSUnavailable]; and
//     "engine failed", where the CALL may never have gone out, is
//     [control.ErrCSMSRefused].
//   - Register a station: the Administration API of the engine. A station
//     that exists gets the new security profile and password.
//   - Set the BootNotification answer: it needs a reference CSMS API that
//     does not exist yet. Until then it returns
//     [control.ErrNotSupported], and the contract answers
//     501 not_supported.
package engine

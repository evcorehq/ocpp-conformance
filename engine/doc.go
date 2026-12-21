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
//   - Register a station, set the BootNotification answer and send a
//     command: they need the engine's 1.6 Command API and the reference
//     CSMS's operator commands, which are built in M1. Until then they
//     return [control.ErrNotSupported], and the contract answers
//     501 not_supported.
package engine

// Package engine is the [control.Target] for the evcore OCPP engine: the
// core (github.com/evcorehq/ocpp) with tcsms
// (github.com/evcorehq/tcsms) as its CSMS.
//
// The engine carries no code that exists only for tests. Every operation
// goes through a public API:
//
//   - Provision an id token: the token API of tcsms,
//     PUT /tokens/{id} with the authorization status, the group, which is
//     the parentIdTag, and the account of the driver (OCPP 2.1). tcsms
//     answers the engine's Decider calls from that table. The
//     token API stores no expiry date, so a request that sets expiryDate
//     gets [control.ErrNotSupported].
//   - Send a command: the operator commands of tcsms, POST
//     /stations/{id}/commands/{action} with the request payload of OCPP 2.1,
//     for a station of every version. The Target changes a request of OCPP 1.6
//     to that form, and the engine puts it back in the words of OCPP 1.6. A
//     command that only OCPP 1.6 has, for example GetConfiguration, keeps the
//     payload of OCPP 1.6. An
//     ExtendedTriggerMessage for a message that TriggerMessage can ask for is
//     [control.ErrNotSupported], because the engine sends TriggerMessage then.
//     tcsms answers only with the station's answer, so [Target.SendCommand]
//     waits a short time for an early refusal and otherwise lets the request
//     finish in the background. An unknown action is
//     [control.ErrNotSupported]; a station that is not connected is
//     [control.ErrCSMSRefused]; an unknown route, which means a wrong URL or
//     an older tcsms, is [control.ErrCSMSUnavailable]; and "engine failed",
//     where the CALL may never have gone out, is [control.ErrCSMSRefused].
//   - Register a station: the Administration API of the engine. A station
//     that exists gets the new security profile and password.
//   - Set the BootNotification answer: tcsms,
//     PUT /stations/{id}/boot-notification with the status and the
//     interval.
//   - Limit a transaction and provide charging profiles (OCPP 2.1): tcsms
//     , PUT /stations/{id}/transaction-limit and
//     PUT /stations/{id}/charging-profiles.
//   - Pay at a terminal (OCPP 2.1): tcsms,
//     POST /stations/{id}/payments, which answers after the station as a
//     command does.
//   - Scan a QR code (OCPP 2.1): the payment page of tcsms. The
//     Target makes the address as a station does, with the one-time password
//     of [Config].WebPaymentSecret, and pushes the button of the page.
package engine

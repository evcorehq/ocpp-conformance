// Package strict proves rule by rule that the engine follows the OCPP spec.
//
// Its tests are end-to-end: they start the real core and the real gateway,
// with PostgreSQL and a queue in Docker, and speak OCPP-J over a websocket as
// a charging station does. Each rule quotes the text of the spec that it
// proves. It must pass against the engine and fail against a faulty copy of
// the conversation, so a rule that checks nothing cannot stay.
//
// A file named in stable.lock is stable. Only the maintainer can change it,
// with a signature: when a stable rule fails, correct the engine, not the
// rule. The file docs/strict.md says how to write a rule and how to make a
// file stable.
package strict

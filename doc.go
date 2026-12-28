// Package conformance holds the conformance kit of the evcore OCPP engine:
// the test rig, the control adapter of the engine, the certification map and
// the discrepancy log.
//
// The kit checks a Central System (CSMS) against the OCPP spec. Octane
// stories drive a simulated Charging Station; CitrineOS is the behaviour
// baseline. A control adapter does the operator steps that some test cases
// need through the public API of one CSMS, so no CSMS carries test-only
// code.
//
// # The parts
//
//   - [github.com/evcorehq/ocpp-conformance/engine] is the control adapter of
//     the engine. The program is cmd/engine-adapter.
//   - [github.com/evcorehq/ocpp-conformance/citrineosv1] is the one of
//     CitrineOS v1.5.1, for the certificates of OCPP 2.0.1.
//   - The folder rig holds the test rig.
//   - The files certification*.md hold the certification map of each OCPP
//     version, and discrepancies.md is the discrepancy log.
//
// This root package has no API. The adapter of the current CitrineOS and the
// package that serves the control contract are in
// [github.com/evcorehq/octane-adapters].
package conformance

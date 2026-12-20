// Package conformance holds the conformance kit of the evcore OCPP engine:
// the test rig, the control adapters, the certification map and the
// discrepancy log.
//
// The kit checks a Central System (CSMS) against the OCPP spec. Octane
// stories drive a simulated Charging Station; CitrineOS is the behaviour
// baseline. A control adapter does the operator steps that some test cases
// need through the public API of one CSMS, so no CSMS carries test-only
// code.
//
// The package has no API yet. The control adapters come in later changes.
package conformance

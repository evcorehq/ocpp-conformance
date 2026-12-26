//go:build e2e

// Package rig_test holds the end-to-end tests of the conformance kit: each
// test starts one rig target, runs the Octane stories against it over a
// real websocket and checks the run report. Nothing is faked. The tests
// need Docker, Go and Git, and run only with the e2e build tag
// (make test-e2e).
package rig_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

const (
	// targetCitrineOS is the rig target of the pinned CitrineOS: the
	// folder of its compose file.
	targetCitrineOS = "citrineos-v2.1.0"
	// targetCertified is the CitrineOS that has an official OCPP 2.0.1
	// certificate. It checks what octane score says about certificates.
	targetCertified = "citrineos-v1.5.1"
	// targetEngine is the rig target of the engine: the gateway, the
	// core, the reference CSMS and PostgreSQL 19.
	targetEngine = "engine"
	runScript    = "run.sh"
	resultsDir   = "../results"
	reportFile   = "octane.json"
	noStories    = 0
	oneReport    = 1
	first        = 0
)

// report is the part of Octane's run report (octane.json) the tests read.
type report struct {
	Summary summary `json:"summary"`
}

// summary counts the stories of one Octane run by result.
type summary struct {
	Total   int `json:"total"`
	Passed  int `json:"passed"`
	Failed  int `json:"failed"`
	Skipped int `json:"skipped"`
}

// TestCitrineOSStoriesPass runs the rig stories against the pinned
// CitrineOS, the behaviour baseline of the engine.
//
//nolint:paralleltest // the rig targets listen on the same host ports
func TestCitrineOSStoriesPass(t *testing.T) {
	runStories(t, targetCitrineOS)
}

// TestCertifiedCitrineOSStoriesPass runs the rig stories against the
// CitrineOS with an official certificate.
//
//nolint:paralleltest // the rig targets listen on the same host ports
func TestCertifiedCitrineOSStoriesPass(t *testing.T) {
	runStories(t, targetCertified)
}

// TestEngineStoriesPass runs the rig stories against the engine, through
// the gateway.
//
//nolint:paralleltest // the rig targets listen on the same host ports
func TestEngineStoriesPass(t *testing.T) {
	runStories(t, targetEngine)
}

// runStories runs rig/run.sh against one target and checks that the run
// stored one new report in which every story passed.
func runStories(t *testing.T, target string) {
	t.Helper()

	before := reports(t, target)

	//nolint:gosec // the target is a constant of this file, not input
	cmd := exec.CommandContext(t.Context(), "bash", runScript, target)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Run()
	if err != nil {
		t.Fatalf("rig/run.sh %s: %v", target, err)
	}

	var added []string

	for path := range reports(t, target) {
		if !before[path] {
			added = append(added, path)
		}
	}

	if len(added) != oneReport {
		t.Fatalf("new reports = %v, want one", added)
	}

	got := readReport(t, added[first])
	if got.Total == noStories || got.Passed != got.Total {
		t.Errorf("summary = %+v, want every story passed", got)
	}
}

// reports returns the report files stored for one target.
func reports(t *testing.T, target string) map[string]bool {
	t.Helper()

	paths, err := filepath.Glob(
		filepath.Join(resultsDir, target, "*", reportFile),
	)
	if err != nil {
		t.Fatalf("list reports: %v", err)
	}

	found := make(map[string]bool, len(paths))
	for _, path := range paths {
		found[path] = true
	}

	return found
}

// readReport reads the summary of one Octane run report.
func readReport(t *testing.T, path string) summary {
	t.Helper()

	//nolint:gosec // the path comes from the results folder of the rig
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read report: %v", err)
	}

	var got report

	err = json.Unmarshal(data, &got)
	if err != nil {
		t.Fatalf("decode report: %v", err)
	}

	return got.Summary
}

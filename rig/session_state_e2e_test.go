//go:build e2e

package rig_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"testing"
	"time"
)

const (
	// sessionStories run one full charging session on station CP01: boot,
	// status, authorize, start, meter values and stop.
	sessionStories = "scenarios/v16/transaction_pluginfirst_accepted.story " +
		"scenarios/v16/meter_values_periodic_accepted.story " +
		"scenarios/v16/transaction_stop_accepted.story"
	// stationData is the REST path of the Data API for the station of the
	// stories, on the core of the engine target.
	stationData = "http://localhost:8080/v1/stations/CP01"
	// apiToken is the token of the core's API in rig/engine/compose.yaml.
	apiToken = "rig-api-token-for-tests-only-0001" //nolint:gosec // test only
	// coreStart bounds the wait for a core that starts.
	coreStart = 30 * time.Second
	// downTime bounds the removal of the target.
	downTime = time.Minute
)

// errStatus means that the Data API did not answer 200 OK.
var errStatus = errors.New("unexpected status")

// chargePoint is the part of the Data API answer for a Charge Point that
// the test reads.
type chargePoint struct {
	OCPP16 struct {
		RegistrationStatus string            `json:"registrationStatus"`
		BootNotification   json.RawMessage   `json:"bootNotification"`
		Connectors         []json.RawMessage `json:"connectors"`
	} `json:"ocpp16"`
}

// transactions is the part of the Data API answer for the transactions of
// a Charge Point that the test reads.
type transactions struct {
	Transactions []struct {
		OCPP16 struct {
			TransactionID   int             `json:"transactionId"`
			StopTransaction json.RawMessage `json:"stopTransaction"`
		} `json:"ocpp16"`
	} `json:"transactions"`
}

// TestEngineKeepsSessionState checks that the core keeps no state of its
// own: after a full session with tcsms, a core that starts
// anew reads the Charge Point and its stopped transactions from PostgreSQL.
// It does not run in parallel: t.Setenv forbids it, and the rig targets
// listen on the same host ports.
func TestEngineKeepsSessionState(t *testing.T) {
	t.Setenv("RIG_STORIES", sessionStories)
	t.Setenv("RIG_KEEP_UP", "1")
	t.Cleanup(removeEngine)

	runStories(t, targetEngine)

	for _, command := range []string{"stop", "start"} {
		err := compose(t.Context(), command)
		if err != nil {
			t.Fatalf("restart the core: %v", err)
		}
	}

	var station chargePoint

	readData(t, stationData+"/state", &station)

	got := station.OCPP16
	if got.RegistrationStatus != "Accepted" ||
		got.BootNotification == nil || len(got.Connectors) == 0 {
		t.Errorf("Charge Point = %+v, want it booted, with connectors", got)
	}

	var saved transactions

	readData(t, stationData+"/transactions", &saved)

	if len(saved.Transactions) == 0 {
		t.Error("the core has no transaction after the restart")
	}

	for _, one := range saved.Transactions {
		stop := one.OCPP16.StopTransaction
		if len(stop) == 0 || string(stop) == "null" {
			t.Errorf(
				"transaction %d is not stopped", one.OCPP16.TransactionID,
			)
		}
	}
}

// removeEngine stops the engine target and deletes its database.
func removeEngine() {
	ctx, cancel := context.WithTimeout(context.Background(), downTime)
	defer cancel()

	_ = exec.CommandContext(ctx, "docker", "compose", "--file", engineCompose,
		"down", "--volumes", "--remove-orphans").Run()
}

// readData decodes the answer of the Data API at url into target. It tries
// again until the core answers.
func readData(t *testing.T, url string, target any) {
	t.Helper()

	deadline := time.Now().Add(coreStart)

	for {
		body, err := get(t.Context(), url)
		if err == nil {
			err = json.Unmarshal(body, target)
		}

		if err == nil {
			return
		}

		if time.Now().After(deadline) {
			t.Fatalf("GET %s: %v", url, err)
		}

		time.Sleep(pollEvery)
	}
}

// get returns the body of a GET that answers 200 OK.
func get(ctx context.Context, url string) ([]byte, error) {
	request, err := http.NewRequestWithContext(
		ctx, http.MethodGet, url, http.NoBody,
	)
	if err != nil {
		return nil, fmt.Errorf("request: %w", err)
	}

	request.Header.Set("Authorization", "Bearer "+apiToken)

	answer, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("send: %w", err)
	}
	defer answer.Body.Close() //nolint:errcheck // the body is read below

	body, err := io.ReadAll(answer.Body)
	if err != nil {
		return nil, fmt.Errorf("read: %w", err)
	}

	if answer.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: %s: %s", errStatus, answer.Status, body)
	}

	return body, nil
}

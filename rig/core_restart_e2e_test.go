//go:build e2e

package rig_test

import (
	"context"
	"net"
	"os"
	"os/exec"
	"sync/atomic"
	"testing"
	"time"
)

const (
	// idleStories connect one station, boot it, answer a Heartbeat, idle
	// for a minute on the open connection, and expect the next Heartbeat
	// to be answered.
	idleStories = "scenarios/v16/station_connection_established.story " +
		"scenarios/v16/station_heartbeat_after_idle.story"
	// gatewayAddress is the station listener of the engine target. The
	// gateway opens it only once the core answers on the queue.
	gatewayAddress = "localhost:9000"
	// restartAfter is how long after the gateway opens the test restarts
	// the core: the station has booted and idles by then.
	restartAfter = 20 * time.Second
	// pollEvery is how often the test checks the gateway listener.
	pollEvery = 500 * time.Millisecond
	// dialTimeout bounds one check of the gateway listener.
	dialTimeout = time.Second
	// engineCompose is the compose file of the engine target.
	engineCompose = "engine/compose.yaml"
	// coreService is the compose service of the core.
	coreService = "core"
)

// TestEngineKeepsSocketWhileCoreRestarts checks the M1 recovery rule of
// the gateway contract (engine ADR 0030): a station keeps its socket while
// the core restarts, and its traffic resumes. Octane holds the station's
// connection; the test restarts the core service while the station idles.
// The story fails if the socket closes or if the Heartbeat after the
// restart gets no answer. It does not run in parallel: t.Setenv forbids
// it, and the rig targets listen on the same host ports.
func TestEngineKeepsSocketWhileCoreRestarts(t *testing.T) {
	t.Setenv("RIG_STORIES", idleStories)

	var restarted atomic.Bool

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	done := make(chan error, oneReport)

	go func() { done <- restartCoreWhenReady(ctx, &restarted) }()

	runStories(t, targetEngine)
	cancel()

	err := <-done
	if err != nil {
		t.Errorf("restart the core: %v", err)
	}

	if !restarted.Load() {
		t.Error("the core was not restarted during the run")
	}
}

// restartCoreWhenReady waits until the gateway accepts connections, then
// restartAfter, then restarts the core service. It returns nil when ctx
// ends first.
func restartCoreWhenReady(ctx context.Context, restarted *atomic.Bool) error {
	ticker := time.NewTicker(pollEvery)
	defer ticker.Stop()

	//nolint:exhaustruct_v5 // defaults are wanted
	dialer := net.Dialer{Timeout: dialTimeout}

	for {
		conn, err := dialer.DialContext(ctx, "tcp", gatewayAddress)
		if err == nil {
			_ = conn.Close()

			break
		}

		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}

	select {
	case <-ctx.Done():
		return nil
	case <-time.After(restartAfter):
	}

	cmd := exec.CommandContext(ctx, "docker", "compose",
		"--file", engineCompose, "restart", coreService)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Run()
	if err != nil {
		return err //nolint:wrapcheck // the caller names the step
	}

	restarted.Store(true)

	return nil
}

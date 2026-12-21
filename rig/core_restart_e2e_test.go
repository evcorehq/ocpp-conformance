//go:build e2e

package rig_test

import (
	"context"
	"errors"
	"fmt"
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
	// stopAfter is how long after the gateway opens the test stops the
	// core. The station has booted and idles by then; it sends its next
	// Heartbeat about 60 seconds after the gateway opens, while the core
	// is down.
	stopAfter = 50 * time.Second
	// downFor is how long the core stays down. It stays below the 30
	// seconds after which the gateway closes the socket (engine ADR 0030).
	downFor = 20 * time.Second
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
// the core is down, the gateway holds the station's CALL, and the core
// answers it once it is back. Octane holds the station's connection; the
// test stops the core service for 20 seconds, and the station sends a
// Heartbeat while it is down. The story fails if the socket closes or if
// that Heartbeat gets no answer within 30 seconds. It does not run in
// parallel: t.Setenv forbids it, and the rig targets listen on the same
// host ports.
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

	if err == nil && !restarted.Load() {
		t.Error("the core was not stopped and started during the run")
	}
}

// restartCoreWhenReady waits until the gateway accepts connections, then
// stopAfter, then stops the core service, waits downFor and starts it
// again. It returns errCancelled when ctx ends first: the run ended before
// the outage was over.
func restartCoreWhenReady(ctx context.Context, restarted *atomic.Bool) error {
	steps := []func(context.Context) error{
		waitForGateway,
		func(ctx context.Context) error { return pause(ctx, stopAfter) },
		func(ctx context.Context) error { return compose(ctx, "stop") },
		func(ctx context.Context) error { return pause(ctx, downFor) },
		func(ctx context.Context) error { return compose(ctx, "start") },
	}

	for _, step := range steps {
		err := step(ctx)
		if err != nil {
			return err
		}
	}

	restarted.Store(true)

	return nil
}

// waitForGateway returns once the gateway accepts TCP connections.
func waitForGateway(ctx context.Context) error {
	ticker := time.NewTicker(pollEvery)
	defer ticker.Stop()

	//nolint:exhaustruct_v5 // defaults are wanted
	dialer := net.Dialer{Timeout: dialTimeout}

	for {
		conn, err := dialer.DialContext(ctx, "tcp", gatewayAddress)
		if err == nil {
			_ = conn.Close()

			return nil
		}

		select {
		case <-ctx.Done():
			return errCancelled
		case <-ticker.C:
		}
	}
}

// errCancelled ends the restart when the run ends first.
var errCancelled = errors.New("the run ended first")

// pause waits for d, or returns errCancelled when ctx ends first.
func pause(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return errCancelled
	case <-time.After(d):
		return nil
	}
}

// compose runs one docker compose command on the core service.
func compose(ctx context.Context, command string) error {
	//nolint:gosec // command is "stop" or "start", from this file
	cmd := exec.CommandContext(ctx, "docker", "compose",
		"--file", engineCompose, command, coreService)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Run()
	if err != nil {
		return fmt.Errorf("docker compose %s %s: %w", command, coreService, err)
	}

	return nil
}

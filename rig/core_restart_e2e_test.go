//go:build e2e

package rig_test

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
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
	// downFor is how long the core stays down at least.
	downFor = 20 * time.Second
	// maxDownFor is how long the core may stay down while the test waits
	// for the station's frame to reach the queue. It stays below the 30
	// seconds after which the gateway closes the socket (engine ADR 0030).
	maxDownFor = 27 * time.Second
	// stationKey is the queue key of the story's station CP01: the word
	// station, its operator and its identity in lower case, with a slash
	// between them (StationKey of the package gateway in ocppapi).
	stationKey = "station/default/cp01"
	// queueService is the compose service of the queue.
	queueService = "queue"
	// coreMessages is the sorted set of the messages for the core. Each one
	// starts with its queue key in hexadecimal and a colon (package redis of
	// ocppqueue).
	coreMessages = "ocppqueue:{core}:messages"
	// pollEvery is how often the test checks the gateway listener.
	pollEvery = 500 * time.Millisecond
	// dialTimeout bounds one check of the gateway listener.
	dialTimeout = time.Second
	// engineCompose is the compose file of the engine target.
	engineCompose = "engine/compose.yaml"
	// coreService is the compose service of the core.
	coreService = "core"
	// noFrames is the count of held frames when none waits.
	noFrames = 0
)

// TestEngineKeepsSocketWhileCoreRestarts checks the M1 recovery rule of
// the gateway contract (engine ADR 0030): a station keeps its socket while
// the core is down, the gateway holds the station's CALL, and the core
// answers it once it is back. Octane holds the station's connection; the
// test stops the core service for 20 to 27 seconds, and the station sends
// a Heartbeat while it is down. The test starts the core again only once
// a frame of the station waits in the queue, and fails when none came
// while the core was down: then no CALL was held. The story fails if the
// socket closes or if that Heartbeat gets no answer within 30 seconds.
// It does not run in parallel: t.Setenv forbids it, and the rig targets
// listen on the same host ports.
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
// stopAfter, then stops the core service. It starts the core again once it
// has been down downFor and a frame of the station waits in the queue, or
// at maxDownFor. It returns errCancelled when ctx ends first: the run ended
// before the outage was over, and errNoHeldFrame when the station sent
// nothing while the core was down.
func restartCoreWhenReady(ctx context.Context, restarted *atomic.Bool) error {
	err := waitForGateway(ctx)
	if err == nil {
		err = pause(ctx, stopAfter)
	}

	if err != nil {
		return err
	}

	stoppedAt := time.Now()

	err = compose(ctx, "stop")
	if err != nil {
		return err
	}

	held := waitForHeldFrame(ctx, stoppedAt)

	err = compose(ctx, "start")
	if err != nil {
		return err
	}

	if held != nil {
		return held
	}

	restarted.Store(true)

	return nil
}

// errNoHeldFrame means no frame of the station reached the queue while the
// core was down, so the run tested no held CALL.
var errNoHeldFrame = errors.New(
	"no frame of the station waited in the queue while the core was down")

// waitForHeldFrame waits until the core has been down downFor, then until
// a frame of the station waits in the queue. The core took every earlier
// frame out of the queue, so this one came after stoppedAt. It gives up at
// maxDownFor with errNoHeldFrame.
func waitForHeldFrame(ctx context.Context, stoppedAt time.Time) error {
	err := pause(ctx, downFor)
	if err != nil {
		return err
	}

	deadline := stoppedAt.Add(maxDownFor)

	for heldFrames(ctx) == noFrames {
		if time.Now().After(deadline) {
			return errNoHeldFrame
		}

		err = pause(ctx, pollEvery)
		if err != nil {
			return err
		}
	}

	return nil
}

// heldFrames counts the messages of the station that wait in the queue for
// the core. A failed command counts as none.
func heldFrames(ctx context.Context) int {
	key := hex.EncodeToString([]byte(stationKey))

	//nolint:gosec // every argument is a constant of this file
	cmd := exec.CommandContext(ctx, "docker", "compose",
		"--file", engineCompose, "exec", "-T", queueService,
		"valkey-cli", "ZLEXCOUNT", coreMessages, "["+key+":", "("+key+";")

	out, err := cmd.Output()
	if err != nil {
		return noFrames
	}

	count, err := strconv.Atoi(strings.TrimSpace(string(out)))
	if err != nil {
		return noFrames
	}

	return count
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

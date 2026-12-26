// Command engine-adapter serves the Octane control contract for the evcore
// OCPP engine, through the public APIs of the engine and of the reference
// CSMS (package engine lists which).
//
// It reads its settings from the environment:
//
//   - CONTROL_LISTEN_ADDRESS: the address of the contract.
//     Default ":8100".
//   - CONTROL_TOKEN: the bearer token that callers must send.
//     Default empty: no token.
//   - REFERENCE_CSMS_URL: the HTTP API of the reference CSMS (token API
//     and operator commands). Default "http://reference-csms:8081".
//   - ENGINE_API_ADDRESS: the API of the engine's core (gRPC, no TLS), for
//     the Administration API. Default "core:8080".
//   - ENGINE_API_TOKEN: the token of that API, the core's OCPP_API_TOKEN.
//   - WEB_PAYMENT_SECRET: the shared secret of the QR codes of OCPP 2.1,
//     the reference CSMS's OCPP_WEB_PAYMENT_SECRET. Default empty: the
//     adapter scans no QR code.
//
// It logs one line per request with log/slog, and stops on SIGINT or
// SIGTERM.
package main

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/evcorehq/ocpp-conformance/engine"
	"github.com/evcorehq/ocppapi/admin"
	"github.com/evcorehq/octane-adapters/control"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	defaultEngineAPI     = "core:8080"
	defaultReferenceCSMS = "http://reference-csms:8081" //nolint:revive // local test network

	// requestTimeout is longer than the engine's own CALL timeout, so a
	// command request ends with the engine's answer, not with ours.
	requestTimeout = 90 * time.Second
	exitFailure    = 1
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(), os.Interrupt, syscall.SIGTERM)

	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	err := run(ctx, os.Getenv, logger, nil)

	stop()

	if err != nil {
		logger.Error("engine-adapter stopped", "error", err)
		os.Exit(exitFailure)
	}
}

// run serves the contract until ctx ends. When ready is not nil, run calls it
// with the listen address.
func run(
	ctx context.Context,
	getenv func(string) string,
	logger *slog.Logger,
	ready func(address string),
) error {
	conn, err := dialEngine(getenv)
	if err != nil {
		return err
	}
	defer conn.Close() //nolint:errcheck // the program ends here

	target, err := newTarget(getenv, conn, logger)
	if err != nil {
		return err
	}

	err = control.Run(ctx, target, control.RunOptions{
		Getenv: getenv, Logger: logger, Ready: ready,
	})
	if err != nil {
		return fmt.Errorf("control contract: %w", err)
	}

	return nil
}

// dialEngine returns the connection to the engine's core. Each call on it
// carries the API token.
func dialEngine(getenv func(string) string) (*grpc.ClientConn, error) {
	conn, err := grpc.NewClient(
		cmp.Or(getenv("ENGINE_API_ADDRESS"), defaultEngineAPI),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithPerRPCCredentials(apiToken(getenv("ENGINE_API_TOKEN"))),
	)
	if err != nil {
		return nil, fmt.Errorf("configure the engine API: %w", err)
	}

	return conn, nil
}

// apiToken sends itself with each call to the engine's core.
type apiToken string

// GetRequestMetadata implements credentials.PerRPCCredentials.
func (t apiToken) GetRequestMetadata(
	context.Context, ...string,
) (map[string]string, error) {
	return map[string]string{"authorization": "Bearer " + string(t)}, nil
}

// RequireTransportSecurity implements credentials.PerRPCCredentials. The
// rig has its own network, without TLS.
func (apiToken) RequireTransportSecurity() bool { return false }

// newTarget builds the engine target from the settings. The outcome of
// a command that outlived its control call goes to the log.
func newTarget(
	getenv func(string) string,
	engineAPI grpc.ClientConnInterface,
	logger *slog.Logger,
) (*engine.Target, error) {
	target, err := engine.New(engine.Config{
		Administration: admin.NewAdministrationServiceClient(engineAPI),
		ReferenceCSMSURL: cmp.Or(
			getenv("REFERENCE_CSMS_URL"), defaultReferenceCSMS),
		HTTPClient: &http.Client{ //nolint:exhaustruct_v5 // defaults are wanted
			Timeout: requestTimeout,
		},
		CommandDone: func(stationID, action string, err error) {
			logger.Info("command finished", "station", stationID,
				"action", action, "error", err)
		},
		WebPaymentSecret: getenv("WEB_PAYMENT_SECRET"),
		CommandWait:      engine.DefaultCommandWait,
	})
	if err != nil {
		return nil, fmt.Errorf("configure the engine target: %w", err)
	}

	return target, nil
}

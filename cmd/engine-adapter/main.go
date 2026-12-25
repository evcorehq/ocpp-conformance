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
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/evcorehq/ocpp-conformance/control"
	"github.com/evcorehq/ocpp-conformance/engine"
	"github.com/evcorehq/ocppapi/admin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	defaultListenAddress = ":8100"
	defaultEngineAPI     = "core:8080"
	defaultReferenceCSMS = "http://reference-csms:8081" //nolint:revive // local test network

	// requestTimeout is longer than the engine's own CALL timeout, so a
	// command request ends with the engine's answer, not with ours.
	requestTimeout    = 90 * time.Second
	readHeaderTimeout = 10 * time.Second
	shutdownTimeout   = 10 * time.Second
	exitFailure       = 1
	// servedBuffer lets Serve return after run stopped reading.
	servedBuffer = 1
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

// run serves the contract until ctx ends. When ready is not nil, run
// sends the listen address on it once it listens.
func run(
	ctx context.Context,
	getenv func(string) string,
	logger *slog.Logger,
	ready chan<- string,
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

	listener, err := new(net.ListenConfig).Listen(ctx, "tcp",
		setting(getenv, "CONTROL_LISTEN_ADDRESS", defaultListenAddress))
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}

	handler := control.NewHandler(target, getenv("CONTROL_TOKEN"))
	server := &http.Server{ //nolint:exhaustruct_v5 // defaults are wanted
		Handler:           logRequests(logger, handler),
		ReadHeaderTimeout: readHeaderTimeout,
	}

	logger.Info("serving the control contract",
		"address", listener.Addr().String())

	if ready != nil {
		ready <- listener.Addr().String()
	}

	served := make(chan error, servedBuffer)

	go func() { served <- server.Serve(listener) }()

	select {
	case err := <-served:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
	}

	return shutdown(ctx, server, served)
}

// dialEngine returns the connection to the engine's core. Each call on it
// carries the API token.
func dialEngine(getenv func(string) string) (*grpc.ClientConn, error) {
	conn, err := grpc.NewClient(
		setting(getenv, "ENGINE_API_ADDRESS", defaultEngineAPI),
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

// shutdown stops the server and waits for Serve to return.
func shutdown(
	ctx context.Context,
	server *http.Server,
	served <-chan error,
) error {
	shutdownCtx, cancel := context.WithTimeout(
		context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()

	err := server.Shutdown(shutdownCtx)
	if err != nil {
		return fmt.Errorf("shut down: %w", err)
	}

	err = <-served
	if !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve: %w", err)
	}

	return nil
}

// newTarget builds the engine target from the settings. The outcome of
// a command that outlived its control call goes to the log.
func newTarget(
	getenv func(string) string,
	engineAPI grpc.ClientConnInterface,
	logger *slog.Logger,
) (*engine.Target, error) {
	target, err := engine.New(engine.Config{
		Administration: admin.NewAdministrationServiceClient(engineAPI),
		ReferenceCSMSURL: setting(
			getenv, "REFERENCE_CSMS_URL", defaultReferenceCSMS),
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

// setting returns the environment variable name, or fallback when it is
// empty.
func setting(getenv func(string) string, name, fallback string) string {
	value := getenv(name)
	if value == "" {
		return fallback
	}

	return value
}

type statusRecorder struct {
	http.ResponseWriter

	status int
}

func (rec *statusRecorder) WriteHeader(status int) {
	rec.status = status
	rec.ResponseWriter.WriteHeader(status)
}

// logRequests logs method, path and answer status of every request. It
// never logs headers, so the bearer token stays out of the log.
func logRequests(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(writer http.ResponseWriter, req *http.Request) {
			rec := &statusRecorder{
				ResponseWriter: writer,
				status:         http.StatusOK,
			}
			next.ServeHTTP(rec, req)
			logger.Info("request", "method", req.Method,
				"path", req.URL.Path, "status", rec.status)
		},
	)
}

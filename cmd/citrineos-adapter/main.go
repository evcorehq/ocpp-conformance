// Command citrineos-adapter serves the Octane control contract for
// CitrineOS v2.1.0.
//
// It reads its settings from the environment:
//
//   - CONTROL_LISTEN_ADDRESS: the address of the contract.
//     Default ":8100".
//   - CONTROL_TOKEN: the bearer token that callers must send.
//     Default empty: no token.
//   - CITRINEOS_API_URL: the CitrineOS REST API.
//     Default "http://citrine:8080".
//   - CITRINEOS_GRAPHQL_URL: the CitrineOS GraphQL API.
//     Default "http://graphql-engine:8080/v1/graphql".
//   - CITRINEOS_GRAPHQL_ADMIN_SECRET: the Hasura admin secret.
//     Default empty: none.
//   - CITRINEOS_TENANT_ID: the CitrineOS tenant. Default "1".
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
	"strconv"
	"syscall"
	"time"

	"github.com/evcorehq/ocpp-conformance/citrineos"
	"github.com/evcorehq/ocpp-conformance/control"
)

const (
	defaultListenAddress = ":8100"
	defaultAPIURL        = "http://citrine:8080"                   //nolint:revive // local test network
	defaultGraphQLURL    = "http://graphql-engine:8080/v1/graphql" //nolint:revive // local test network
	defaultTenantID      = "1"

	requestTimeout    = 30 * time.Second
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
		logger.Error("citrineos-adapter stopped", "error", err)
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
	target, err := newTarget(getenv)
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

// newTarget builds the CitrineOS target from the settings.
func newTarget(getenv func(string) string) (*citrineos.Target, error) {
	tenant, err := strconv.Atoi(
		setting(getenv, "CITRINEOS_TENANT_ID", defaultTenantID))
	if err != nil {
		return nil, fmt.Errorf("CITRINEOS_TENANT_ID: %w", err)
	}

	target, err := citrineos.New(citrineos.Config{
		APIURL: setting(getenv, "CITRINEOS_API_URL", defaultAPIURL),
		GraphQLURL: setting(
			getenv, "CITRINEOS_GRAPHQL_URL", defaultGraphQLURL),
		GraphQLAdminSecret: getenv("CITRINEOS_GRAPHQL_ADMIN_SECRET"),
		TenantID:           tenant,
		HTTPClient: &http.Client{ //nolint:exhaustruct_v5 // defaults are wanted
			Timeout: requestTimeout,
		},
		Now: nil,
	})
	if err != nil {
		return nil, fmt.Errorf("configure CitrineOS: %w", err)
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

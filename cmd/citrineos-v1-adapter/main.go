// Command citrineos-v1-adapter serves the Octane control contract for CitrineOS
// v1.5.1 (package citrineosv1).
//
// It reads its settings from the environment:
//
//   - CONTROL_LISTEN_ADDRESS: the address of the contract.
//     Default ":8100".
//   - CONTROL_TOKEN: the bearer token that callers must send.
//     Default empty: no token.
//   - CITRINEOS_API_URL: the CitrineOS REST API.
//     Default "http://citrine:8080".
//   - HASURA_SCHEMA_URL: the schema API of the Hasura engine.
//     Default "http://graphql-engine:8080/v2/query".
//
// It logs one line per request with log/slog, and stops on SIGINT or
// SIGTERM.
package main

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/evcorehq/ocpp-conformance/citrineosv1"
	"github.com/evcorehq/octane-adapters/control"
)

const (
	defaultAPIURL    = "http://citrine:8080"                 //nolint:revive // local test network
	defaultSchemaURL = "http://graphql-engine:8080/v2/query" //nolint:revive // local test network

	requestTimeout = 30 * time.Second
	exitFailure    = 1
)

func main() {
	err := run(context.Background(), os.Getenv, os.Stderr, nil)
	if err != nil {
		slog.Error("citrineos-v1-adapter stopped", "error", err)
		os.Exit(exitFailure)
	}
}

// run serves the contract until ctx ends or the program gets a signal. When
// ready is not nil, run calls it with the listen address.
func run(
	ctx context.Context,
	getenv func(string) string,
	log io.Writer,
	ready func(address string),
) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger := slog.New(slog.NewTextHandler(log, nil))
	target := citrineosv1.New(citrineosv1.Config{
		HTTPClient: &http.Client{ //nolint:exhaustruct_v5 // defaults are wanted
			Timeout: requestTimeout,
		},
		APIURL:    cmp.Or(getenv("CITRINEOS_API_URL"), defaultAPIURL),
		SchemaURL: cmp.Or(getenv("HASURA_SCHEMA_URL"), defaultSchemaURL),
	})

	err := control.Run(ctx, target, control.RunOptions{
		Getenv: getenv, Logger: logger, Ready: ready,
	})
	if err != nil {
		return fmt.Errorf("control contract: %w", err)
	}

	return nil
}

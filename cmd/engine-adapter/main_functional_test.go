//go:build !unit && !integration

package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/evcorehq/ocppapi/admin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

const (
	startTimeout = 5 * time.Second
	oneResult    = 1
)

func env(values map[string]string) func(string) string {
	return func(name string) string { return values[name] }
}

func TestRunServesAndStops(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(t.Context())
	ready := make(chan string, oneResult)
	done := make(chan error, oneResult)
	logger := slog.New(slog.DiscardHandler)
	settings := env(map[string]string{
		"CONTROL_LISTEN_ADDRESS": "127.0.0.1:0",
		"CONTROL_TOKEN":          "secret",
	})

	go func() {
		done <- run(ctx, settings, logger,
			func(address string) { ready <- address })
	}()

	var addr string

	select {
	case addr = <-ready:
	case <-time.After(startTimeout):
		t.Fatal("run did not start")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPut,
		"http://"+addr+"/v1/stations/CP01",
		strings.NewReader(`{"ocppVersion":"1.6"}`))
	if err != nil {
		t.Fatal(err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}

	_ = resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401 without the token", resp.StatusCode)
	}

	cancel()

	err = <-done
	if err != nil {
		t.Fatalf("run = %v, want nil after cancel", err)
	}
}

func TestRunBadSettings(t *testing.T) {
	t.Parallel()

	logger := slog.New(slog.DiscardHandler)
	bad := []map[string]string{
		{"REFERENCE_CSMS_URL": "reference-csms:8081"},
		{"CONTROL_LISTEN_ADDRESS": "127.0.0.1:-1"},
	}

	for _, values := range bad {
		err := run(t.Context(), env(values), logger, nil)
		if err == nil {
			t.Errorf("run(%v) = nil, want an error", values)
		}
	}
}

// core is an Administration API that keeps the Authorization of each call.
type core struct {
	admin.UnimplementedAdministrationServiceServer

	seen chan []string
}

func (c *core) CreateStation(
	ctx context.Context, _ *admin.CreateStationRequest,
) (*admin.CreateStationResponse, error) {
	c.seen <- metadata.ValueFromIncomingContext(ctx, "authorization")

	return new(admin.CreateStationResponse), nil
}

// The adapter sends ENGINE_API_TOKEN to the core.
func TestDialEngineSendsToken(t *testing.T) {
	t.Parallel()

	listener, err := new(net.ListenConfig).Listen(
		t.Context(), "tcp", "127.0.0.1:0",
	)
	if err != nil {
		t.Fatal(err)
	}

	served := new(core)
	served.seen = make(chan []string, oneResult)

	server := grpc.NewServer()
	admin.RegisterAdministrationServiceServer(server, served)

	go func() { _ = server.Serve(listener) }()

	t.Cleanup(server.Stop)

	conn, err := dialEngine(env(map[string]string{
		"ENGINE_API_ADDRESS": listener.Addr().String(),
		"ENGINE_API_TOKEN":   "secret",
	}))
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = conn.Close() }()

	_, err = admin.NewAdministrationServiceClient(conn).CreateStation(
		t.Context(), new(admin.CreateStationRequest),
	)
	if err != nil {
		t.Fatal(err)
	}

	want := []string{"Bearer secret"}
	if got := <-served.seen; !slices.Equal(got, want) {
		t.Errorf("authorization = %q, want %q", got, want)
	}
}

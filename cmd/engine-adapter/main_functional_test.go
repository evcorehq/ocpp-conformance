//go:build !unit && !integration

package main

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"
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

	go func() { done <- run(ctx, settings, logger, ready) }()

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
	//nolint:gosec // G101: the setting holds a URL, not a credential
	bad := []map[string]string{
		{"REFERENCE_CSMS_TOKEN_API_URL": "reference-csms:8081"},
		{"CONTROL_LISTEN_ADDRESS": "127.0.0.1:-1"},
	}

	for _, values := range bad {
		err := run(t.Context(), env(values), logger, nil)
		if err == nil {
			t.Errorf("run(%v) = nil, want an error", values)
		}
	}
}

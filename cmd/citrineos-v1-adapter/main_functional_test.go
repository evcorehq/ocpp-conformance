//go:build !unit && !integration

package main

import (
	"context"
	"io"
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
	settings := env(map[string]string{
		"CONTROL_LISTEN_ADDRESS": "127.0.0.1:0",
		"CONTROL_TOKEN":          "secret",
	})

	go func() {
		done <- run(ctx, settings, io.Discard,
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
		strings.NewReader(`{"ocppVersion":"2.0.1"}`))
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

	settings := env(map[string]string{"CONTROL_LISTEN_ADDRESS": "127.0.0.1:-1"})

	err := run(t.Context(), settings, io.Discard, nil)
	if err == nil {
		t.Error("run accepts a wrong address")
	}
}

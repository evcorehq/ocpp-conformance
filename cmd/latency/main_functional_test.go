//go:build !unit && !integration

package main

import (
	"bufio"
	"context"
	"io"
	"log/slog"
	"net"
	"testing"
	"time"
)

const (
	anyPort     = "127.0.0.1:0"
	testTimeout = 5 * time.Second
	testDelay   = 50 * time.Millisecond
	oneRoute    = 1
	endOfLine   = '\n'
	message     = "first and only\n"
)

// echo returns the address of a server that sends back what it gets.
func echo(t *testing.T) string {
	t.Helper()

	listener, err := new(net.ListenConfig).Listen(t.Context(), network, anyPort)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = listener.Close() })

	go func() {
		for {
			conn, acceptErr := listener.Accept()
			if acceptErr != nil {
				return
			}

			go copyBack(conn)
		}
	}()

	return listener.Addr().String()
}

// copyBack sends back what the connection gets.
func copyBack(conn net.Conn) {
	_, _ = io.Copy(conn, conn)
	_ = conn.Close()
}

// start runs the program with one route to target. It returns a connection
// through the route, and a function that stops the program and gives its error.
func start(t *testing.T, target string) (net.Conn, func() error) {
	t.Helper()

	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)

	env := map[string]string{
		routesKey:       anyPort + "=" + target,
		"LATENCY_DELAY": testDelay.String(),
	}
	ready := make(chan string, oneRoute)
	done := make(chan error, oneRoute)

	go func() {
		done <- run(ctx, func(key string) string { return env[key] },
			slog.New(slog.DiscardHandler), ready)
	}()

	conn, err := new(net.Dialer).DialContext(ctx, network, <-ready)
	if err != nil {
		t.Fatal(err)
	}

	err = conn.SetDeadline(time.Now().Add(testTimeout))
	if err != nil {
		t.Fatal(err)
	}

	return conn, func() error {
		cancel()

		return <-done
	}
}

func TestRunDelaysTheStation(t *testing.T) {
	t.Parallel()

	conn, stop := start(t, echo(t))
	reader := bufio.NewReader(conn)
	begin := time.Now()

	_, err := io.WriteString(conn, message)
	if err != nil {
		t.Fatal(err)
	}

	got, err := reader.ReadString(endOfLine)
	if err != nil || got != message {
		t.Fatalf("message = %q, %v, want %q", got, err, message)
	}

	if elapsed := time.Since(begin); elapsed < testDelay {
		t.Errorf("message took %s, want at least %s", elapsed, testDelay)
	}

	err = stop()
	if err != nil {
		t.Errorf("run: %v", err)
	}

	_, err = reader.ReadByte()
	if err == nil {
		t.Error("the connection is open after the program stopped")
	}
}

func TestRunClosesWithoutTarget(t *testing.T) {
	t.Parallel()

	listener, err := new(net.ListenConfig).Listen(t.Context(), network, anyPort)
	if err != nil {
		t.Fatal(err)
	}

	target := listener.Addr().String()
	_ = listener.Close()

	conn, _ := start(t, target)

	_, err = bufio.NewReader(conn).ReadByte()
	if err == nil {
		t.Error("the connection is open without a target")
	}
}

func TestRunSettings(t *testing.T) {
	t.Parallel()

	tests := map[string]map[string]string{
		"no routes":     {},
		"no target":     {routesKey: anyPort},
		"wrong address": {routesKey: "nowhere=" + anyPort},
		"wrong delay": {
			routesKey:       anyPort + "=" + anyPort,
			"LATENCY_DELAY": "soon",
		},
	}

	for name, env := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			err := run(t.Context(), func(key string) string { return env[key] },
				slog.New(slog.DiscardHandler), nil)
			if err == nil {
				t.Error("run accepts the settings")
			}
		})
	}
}

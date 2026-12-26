// Command latency forwards TCP connections to a CSMS and delays what the
// station sends, as a mobile network does.
//
// In the rig, a station and its CSMS run on one machine, so a message arrives
// less than a millisecond after the handshake. No real station is that fast. A
// CSMS that is not ready yet can lose that message, and then a story measures
// the speed of the rig and not the CSMS.
//
// It reads its settings from the environment:
//
//   - LATENCY_ROUTES: the routes, separated by spaces. A route is the address
//     to listen on, "=", and the address of the CSMS. Example:
//     ":8081=citrine:8081 :8082=citrine:8082". Required.
//   - LATENCY_DELAY: the delay, as a Go duration. Default "100ms".
//
// It reads no message, so it forwards TLS too. The program stops on SIGINT or
// SIGTERM.
package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

const (
	routesKey    = "LATENCY_ROUTES"
	network      = "tcp"
	defaultDelay = "100ms"
	bufferSize   = 32 * 1024
	// queueSize is how many chunks can wait for their time.
	queueSize   = 1024
	exitFailure = 1
)

var errRoute = errors.New(routesKey + " needs <listen address>=<target>")

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(), os.Interrupt, syscall.SIGTERM)

	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	err := run(ctx, os.Getenv, logger, nil)

	stop()

	if err != nil {
		logger.Error("latency stopped", "error", err)
		os.Exit(exitFailure)
	}
}

// proxy forwards connections with a delay.
type proxy struct {
	logger *slog.Logger
	delay  time.Duration
}

// chunk is data of the station, and the time to forward it.
type chunk struct {
	due  time.Time
	data []byte
}

// run forwards until ctx ends. When ready is not nil, run sends the address of
// each route on it once it listens.
func run(
	ctx context.Context,
	getenv func(string) string,
	logger *slog.Logger,
	ready chan<- string,
) error {
	delay, err := time.ParseDuration(
		cmp.Or(getenv("LATENCY_DELAY"), defaultDelay))
	if err != nil {
		return fmt.Errorf("LATENCY_DELAY: %w", err)
	}

	forward := proxy{logger: logger, delay: delay}

	for route := range strings.SplitSeq(getenv(routesKey), " ") {
		address, err := forward.open(ctx, route)
		if err != nil {
			return err
		}

		if ready != nil {
			ready <- address
		}
	}

	<-ctx.Done()

	return nil
}

// open starts to forward the connections of a route, until ctx ends. It returns
// the address that it listens on.
func (p proxy) open(ctx context.Context, route string) (string, error) {
	address, target, ok := strings.Cut(route, "=")
	if !ok {
		return "", fmt.Errorf("%w: %q", errRoute, route)
	}

	listener, err := new(net.ListenConfig).Listen(ctx, network, address)
	if err != nil {
		return "", fmt.Errorf("listen: %w", err)
	}

	context.AfterFunc(ctx, func() { _ = listener.Close() })

	go p.serve(ctx, listener, target)

	bound := listener.Addr().String()
	p.logger.Info("forwarding",
		"address", bound, "target", target, "delay", p.delay)

	return bound, nil
}

// serve forwards each connection of the listener until it closes.
func (p proxy) serve(
	ctx context.Context, listener net.Listener, target string,
) {
	for {
		station, err := listener.Accept()
		if err != nil {
			return
		}

		go p.forward(ctx, station, target)
	}
}

// forward connects the station to the target until one of them closes.
func (p proxy) forward(ctx context.Context, station net.Conn, target string) {
	csms, err := new(net.Dialer).DialContext(ctx, network, target)
	if err != nil {
		p.logger.Error("connect", "target", target, "error", err)

		_ = station.Close()

		return
	}

	stop := context.AfterFunc(ctx, func() {
		_ = station.Close()
		_ = csms.Close()
	})
	defer stop()

	queue := make(chan chunk, queueSize)

	go p.read(station, queue)

	go func() {
		_, _ = io.Copy(station, csms)
		_ = station.Close()
	}()

	write(csms, queue)

	_ = csms.Close()
}

// read queues what the station sends until it closes.
func (p proxy) read(station io.Reader, queue chan<- chunk) {
	defer close(queue)

	for {
		buffer := make([]byte, bufferSize)

		size, err := station.Read(buffer)
		queue <- chunk{due: time.Now().Add(p.delay), data: buffer[:size]}

		if err != nil {
			return
		}
	}
}

// write sends each chunk when it is due. After a failure it only empties the
// queue, so that read can end.
func write(csms io.Writer, queue <-chan chunk) {
	var err error

	for next := range queue {
		if err != nil {
			continue
		}

		time.Sleep(time.Until(next.due))

		_, err = csms.Write(next.data)
	}
}

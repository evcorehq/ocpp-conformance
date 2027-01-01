//go:build e2e

package strict_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	// apiToken is the token of the API of the core under test.
	apiToken = "strict-api-token-for-tests-only-0001" //nolint:gosec // test only
	// startTime bounds the start of a container or a program.
	startTime = time.Minute
	// apiTime bounds one request to the API. A command waits for the
	// commands before it, and for a station that does not answer.
	apiTime   = 2 * time.Minute
	pollEvery = 100 * time.Millisecond
	dialTime  = time.Second
)

// The addresses of the engine under test, set once by TestMain.
var (
	stationAddress string
	// secureAddress is the one of a second gateway, which speaks TLS.
	secureAddress string
	apiAddress    string
)

var (
	errSettings = errors.New(
		"set STRICT_CORE, STRICT_GATEWAY and STRICT_SPEC, or run make test-strict")
	errStart  = errors.New("does not start")
	errStatus = errors.New("unexpected status")
)

// TestMain starts one engine for all rules: they run at the same time, each
// one with a station of its own.
func TestMain(m *testing.M) {
	code, err := runWithEngine(m)
	if err != nil {
		fmt.Fprintln(os.Stderr, "strict:", err)

		code = 1
	}

	os.Exit(code)
}

// runWithEngine starts PostgreSQL, the queue, the CSMS, the core and two
// gateways, one of them with TLS, runs the tests and stops everything.
func runWithEngine(m *testing.M) (int, error) {
	core, gateway := os.Getenv("STRICT_CORE"), os.Getenv("STRICT_GATEWAY")
	if core == "" || gateway == "" || os.Getenv("STRICT_SPEC") == "" {
		return 0, errSettings
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	database, remove, err := container(ctx, "5432",
		"--env", "POSTGRES_USER=ocpp", "--env", "POSTGRES_PASSWORD=ocpp",
		"postgres:16")
	defer remove()

	if err != nil {
		return 0, err
	}

	queue, remove, err := container(ctx, "6379",
		"valkey/valkey:9", "valkey-server", "--appendonly", "yes")
	defer remove()

	if err != nil {
		return 0, err
	}

	csms, err := serveCSMS()
	if err != nil {
		return 0, err
	}

	apiAddress, stationAddress = freeAddress(), freeAddress()
	queueURL := "OCPP_QUEUE_URL=redis://" + queue + "/0"

	stop, err := program(ctx, core, apiAddress, queueURL,
		"OCPP_DATABASE_URL=postgres://ocpp:ocpp@"+database+
			"/ocpp?sslmode=disable",
		"OCPP_API_LISTEN_ADDRESS="+apiAddress, "OCPP_API_TOKEN="+apiToken,
		"OCPP_DECIDER_ADDRESS="+csms)
	defer stop()

	if err != nil {
		return 0, err
	}

	stop, err = program(ctx, gateway, stationAddress, queueURL,
		"OCPP_STATION_LISTEN_ADDRESS="+stationAddress,
		"OCPP_GATEWAY_ID=strict")
	defer stop()

	if err != nil {
		return 0, err
	}

	folder, err := os.MkdirTemp("", "strict")
	if err != nil {
		return 0, fmt.Errorf("folder of the certificates: %w", err)
	}

	defer func() { _ = os.RemoveAll(folder) }()

	secure, err := writeTLS(folder)
	if err != nil {
		return 0, err
	}

	secureAddress = freeAddress()

	stop, err = program(ctx, gateway, secureAddress, append(secure, queueURL,
		"OCPP_STATION_LISTEN_ADDRESS="+secureAddress,
		"OCPP_GATEWAY_ID=strict-tls")...)
	defer stop()

	if err != nil {
		return 0, err
	}

	return m.Run(), nil
}

// container starts a container and returns the host address of its port and
// the function that removes it.
func container(
	ctx context.Context, port string, args ...string,
) (string, func(), error) {
	args = append(
		[]string{"run", "--detach", "--publish", "127.0.0.1::" + port}, args...,
	)

	id, err := docker(ctx, args...)
	if err != nil {
		return "", func() {}, err
	}

	remove := func() {
		_, _ = docker(ctx, "rm", "--force", "--volumes", id)
	}

	address, err := docker(ctx, "port", id, port+"/tcp")

	return address, remove, err
}

// docker runs one docker command and returns what it prints.
func docker(ctx context.Context, args ...string) (string, error) {
	command := exec.CommandContext(ctx, "docker", args...)
	command.Stderr = os.Stderr

	output, err := command.Output()
	if err != nil {
		return "", fmt.Errorf("docker %s: %w", args[0], err)
	}

	return strings.TrimSpace(string(output)), nil
}

// program starts the core or the gateway and waits until it listens. It
// starts it again when it ends early, because the database may not take
// connections yet. The program writes its log to STRICT_LOGS, when it is set.
func program(
	ctx context.Context, path, address string, settings ...string,
) (func(), error) {
	log := io.Discard

	if folder := os.Getenv("STRICT_LOGS"); folder != "" {
		_, port, _ := net.SplitHostPort(address)

		file, err := os.Create(
			filepath.Join(folder, filepath.Base(path)+"-"+port+".log"),
		)
		if err != nil {
			return func() {}, fmt.Errorf("log: %w", err)
		}

		log = file
	}

	ctx, cancel := context.WithCancel(ctx)
	ended := make(chan struct{})

	go func() {
		defer close(ended)

		for ctx.Err() == nil {
			command := exec.CommandContext(ctx, path)
			command.Env = append(os.Environ(), settings...)
			command.Stdout, command.Stderr = log, log
			_ = command.Run()

			time.Sleep(pollEvery)
		}
	}()

	stop := func() {
		cancel()
		<-ended
	}

	for deadline := time.Now().Add(startTime); time.Now().Before(deadline); {
		dialer := net.Dialer{Timeout: dialTime}

		socket, err := dialer.DialContext(ctx, "tcp", address)
		if err == nil {
			_ = socket.Close()

			return stop, nil
		}

		time.Sleep(pollEvery)
	}

	return stop, fmt.Errorf("%s %w in %v", path, errStart, startTime)
}

// freeAddress returns a local address that no program uses.
func freeAddress() string {
	listener, err := (&net.ListenConfig{}).Listen(
		context.Background(), "tcp", "127.0.0.1:0",
	)
	if err != nil {
		panic(err)
	}

	defer func() { _ = listener.Close() }()

	return listener.Addr().String()
}

// api sends one request to the API of the core.
func api(ctx context.Context, path, body string) error {
	ctx, cancel := context.WithTimeout(ctx, apiTime)
	defer cancel()

	request, err := http.NewRequestWithContext(
		ctx, http.MethodPost, "http://"+apiAddress+path,
		strings.NewReader(body),
	)
	if err != nil {
		return fmt.Errorf("request: %w", err)
	}

	request.Header.Set("Authorization", "Bearer "+apiToken)

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return fmt.Errorf("send: %w", err)
	}

	defer func() { _ = response.Body.Close() }()

	answer, err := io.ReadAll(response.Body)
	if err != nil {
		return fmt.Errorf("read: %w", err)
	}

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: %s: %s", errStatus, response.Status, answer)
	}

	return nil
}

// register adds a station without a security profile to the registry of the
// engine.
func register(p *probe, id string) {
	registerWith(p, id, "")
}

// registerWith adds a station with more fields, such as `"securityProfile":3`.
func registerWith(p *probe, id, fields string) {
	if fields != "" {
		fields = "," + fields
	}

	err := api(
		p.t.Context(), "/v1/stations", `{"stationId":"`+id+`"`+fields+`}`,
	)
	if err != nil {
		p.fatalf("register %s: %v", id, err)
	}
}

// command asks the engine to send a request to the station. It returns at
// once: the channel gets the answer of the API.
func (s *station) command(action, body string) <-chan error {
	done := make(chan error, 1)

	go func() {
		done <- api(s.probe.t.Context(),
			"/v1/stations/"+s.id+"/commands/"+action, body)
	}()

	return done
}

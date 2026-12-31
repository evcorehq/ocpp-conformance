//go:build e2e

package strict_test

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
)

const (
	// answerTime bounds the wait for a frame that must come. It is longer
	// than the 10 seconds that the engine gives the CSMS.
	answerTime = 20 * time.Second
	// quietTime is how long a check listens for a frame that must not come.
	quietTime = 1500 * time.Millisecond

	// statusAccepted is the answer of the station to a command.
	statusAccepted = `{"status":"Accepted"}`

	callType   = 2
	resultType = 3
	errorType  = 4
	// resultErrorType is the answer to a wrong CALLRESULT, since OCPP 2.1.
	resultErrorType = 5
)

// identities numbers the stations, so that no two checks share one.
var identities atomic.Int64

// frame is one OCPP-J message that the station received.
type frame struct {
	text    string
	kind    int
	id      string
	action  string // of a CALL
	code    string // of a CALLERROR or CALLRESULTERROR
	payload json.RawMessage
}

// station is a charging station on a raw websocket.
type station struct {
	probe  *probe
	id     string
	socket *websocket.Conn
	frames chan string
	closed chan struct{}
	sent   int
}

// identity returns a new station identity. The fake CSMS reads the prefix:
// it answers Pending to pending-1 and Rejected to rejected-2.
func identity(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, identities.Add(1))
}

// connect registers a station and opens its websocket.
func connect(p *probe, prefix string) *station {
	id := identity(prefix)
	register(p, id)

	one, status, err := dial(p, id, p.version)
	if err != nil {
		p.fatalf("connect: HTTP %d: %v", status, err)
	}

	return one
}

// door is how a station connects: without TLS and without a password when it is
// empty.
type door struct {
	// config is the TLS configuration. With it, the station goes to the
	// gateway that speaks TLS.
	config *tls.Config
	// password goes into the Authorization header.
	password string
}

// dial opens a websocket for the identity. It returns the HTTP status of a
// refused connection.
func dial(p *probe, id, subprotocol string) (*station, int, error) {
	return dialAt(p, id, subprotocol, door{})
}

// dialAt is dial for a station that connects in another way.
func dialAt(
	p *probe, id, subprotocol string, at door,
) (*station, int, error) {
	p.dials++

	if p.fault.door != nil {
		changed := p.fault.door(p, p.dials, at)
		if changed != at {
			p.acted.Store(true)
		}

		at = changed
	}

	if p.fault.path != nil {
		id = p.fault.path(p)
		p.acted.Store(true)
	}

	if p.fault.offer != "" {
		subprotocol = p.fault.offer
		p.acted.Store(true)
	}

	ctx, cancel := context.WithTimeout(p.t.Context(), answerTime)
	defer cancel()

	options := &websocket.DialOptions{
		Subprotocols: []string{subprotocol}, HTTPHeader: http.Header{},
	}
	address := "ws://" + stationAddress + "/" + id

	if at.password != "" {
		options.HTTPHeader.Set("Authorization", "Basic "+
			base64.StdEncoding.EncodeToString([]byte(id+":"+at.password)))
	}

	if at.config != nil {
		address = "wss://" + secureAddress + "/" + id
		options.HTTPClient = &http.Client{
			Transport: &http.Transport{TLSClientConfig: at.config},
		}
	}

	socket, response, err := websocket.Dial(ctx, address, options)
	if err != nil {
		if response != nil {
			return nil, response.StatusCode, fmt.Errorf("dial: %w", err)
		}

		return nil, 0, fmt.Errorf("dial: %w", err)
	}

	one := &station{
		probe: p, id: id, socket: socket,
		frames: make(chan string, 100), closed: make(chan struct{}),
	}
	p.t.Cleanup(func() { _ = socket.CloseNow() })

	go one.read()

	return one, http.StatusSwitchingProtocols, nil
}

// read passes on what the engine sends, changed by the fault.
func (s *station) read() {
	for {
		_, data, err := s.socket.Read(context.Background())
		if err != nil {
			if s.probe.fault.open {
				s.probe.acted.Store(true)

				return
			}

			close(s.closed)

			return
		}

		texts := []string{string(data)}
		if s.probe.fault.receive != nil {
			texts = s.probe.fault.receive(string(data))
			if len(texts) != 1 || texts[0] != string(data) {
				s.probe.acted.Store(true)
			}
		}

		for _, text := range texts {
			s.frames <- text
		}
	}
}

// send writes one frame to the engine.
func (s *station) send(text string) {
	ctx, cancel := context.WithTimeout(context.Background(), answerTime)
	defer cancel()

	err := s.socket.Write(ctx, websocket.MessageText, []byte(text))
	if err != nil {
		s.probe.fatalf("send %s: %v", text, err)
	}

	if s.probe.fault.reply != nil {
		if answer := s.probe.fault.reply(text); answer != "" {
			s.probe.acted.Store(true)
			s.frames <- answer
		}
	}
}

// errQuiet means that no frame came in time.
var errQuiet = errors.New("no frame")

// next returns the next frame, or errQuiet when none comes within limit.
func (s *station) next(limit time.Duration) (frame, error) {
	select {
	case text := <-s.frames:
		return parse(s.probe, text), nil
	case <-time.After(limit):
		return frame{}, errQuiet
	}
}

// want returns the next frame. It ends the check when none comes.
func (s *station) want(what string) frame {
	got, err := s.next(answerTime)
	if err != nil {
		s.probe.fatalf("%s: %v in %v", what, err, answerTime)
	}

	return got
}

// quiet ends the check when a frame comes.
func (s *station) quiet(why string) {
	got, err := s.next(quietTime)
	if err == nil {
		s.probe.fatalf("%s, but the station got %s", why, got.text)
	}
}

// ended ends the check when the engine leaves the connection open.
func (s *station) ended() {
	select {
	case <-s.closed:
	case <-time.After(answerTime):
		s.probe.fatalf("the connection is still open after %v", answerTime)
	}
}

// call sends a CALL and returns the frame that comes back. It does not judge
// the answer.
func (s *station) call(action, payload string) (string, frame) {
	s.sent++
	id := fmt.Sprintf("%s-call-%d", s.id, s.sent)
	s.send(fmt.Sprintf(`[2,"%s","%s",%s]`, id, action, payload))

	return id, s.want("answer to " + action)
}

// result sends a CALL and returns the payload of its CALLRESULT.
func (s *station) result(action, payload string) json.RawMessage {
	id, got := s.call(action, payload)
	if got.kind != resultType || got.id != id {
		s.probe.fatalf("answer to %s %q: got %s, want its CALLRESULT",
			action, id, got.text)
	}

	return got.payload
}

// refused sends a CALL and wants a CALLERROR with this code.
func (s *station) refused(action, payload, code string) {
	id, got := s.call(action, payload)
	if got.kind != errorType || got.id != id || got.code != code {
		s.probe.fatalf("answer to %s %s: got %s, want CALLERROR %s",
			action, payload, got.text, code)
	}
}

// answer sends the CALLRESULT of a CALL that the station received.
func (s *station) answer(request frame, payload string) {
	s.send(fmt.Sprintf(`[3,"%s",%s]`, request.id, payload))
}

// boot sends the BootNotification of the version and returns the status.
func (s *station) boot() string {
	request := `{"reason":"PowerUp",` +
		`"chargingStation":{"vendorName":"V","model":"M"}}`
	if s.probe.version == ocpp16 {
		request = `{"chargePointVendor":"V","chargePointModel":"M"}`
	}

	return decode[struct{ Status string }](
		s.probe, s.result("BootNotification", request),
	).Status
}

// accepted connects a station and boots it.
func accepted(p *probe) *station {
	one := connect(p, "accepted")

	if status := one.boot(); status != "Accepted" {
		p.fatalf("boot: got status %s, want Accepted", status)
	}

	return one
}

// parse reads the fields that each message type has.
func parse(p *probe, text string) frame {
	parts := decode[[]json.RawMessage](p, json.RawMessage(text))
	if len(parts) < resultType {
		p.fatalf("the frame %s has %d fields", text, len(parts))
	}

	got := frame{
		text: text, kind: decode[int](p, parts[0]),
		id: decode[string](p, parts[1]),
	}

	switch got.kind {
	case callType:
		got.action = decode[string](p, parts[2])
		got.payload = parts[len(parts)-1]
	case errorType, resultErrorType:
		got.code = decode[string](p, parts[2])
	default:
		got.payload = parts[2]
	}

	return got
}

// now is the current time in the form of the spec.
func now() string {
	return time.Now().UTC().Format(time.RFC3339)
}

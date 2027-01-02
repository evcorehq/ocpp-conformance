//go:build e2e

package strict_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

// deflate is the compression extension of RFC 7692.
const deflate = "permessage-deflate"

// serverWindow is the parameter that a server takes only when it repeats it.
const serverWindow = "server_max_window_bits"

// handshake opens a WebSocket with the offer of compression, and returns the
// extensions that the engine takes.
func handshake(p *probe, id, offer string) string {
	ctx, cancel := context.WithTimeout(p.t.Context(), answerTime)
	defer cancel()

	request, err := http.NewRequestWithContext(
		ctx, http.MethodGet, "http://"+stationAddress+"/"+id, nil,
	)
	if err != nil {
		p.fatalf("handshake: %v", err)
	}

	request.Header = http.Header{
		"Connection":               {"Upgrade"},
		"Upgrade":                  {"websocket"},
		"Sec-Websocket-Version":    {"13"},
		"Sec-Websocket-Key":        {"dGhlIHNhbXBsZSBub25jZQ=="},
		"Sec-Websocket-Protocol":   {p.version},
		"Sec-Websocket-Extensions": {offer},
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		p.fatalf("handshake: %v", err)
	}

	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusSwitchingProtocols {
		p.fatalf("the offer %q: got HTTP %d", offer, response.StatusCode)
	}

	taken := response.Header.Get("Sec-WebSocket-Extensions")
	if p.fault.receive != nil {
		p.acted.Store(true)

		taken = strings.Join(p.fault.receive(taken), "")
	}

	return taken
}

// wrongOffersAreDeclined offers compression in the right way, which the engine
// must take, and then in ways that a server must decline (RFC 7692, section
// 7.1).
func wrongOffersAreDeclined(p *probe) {
	const window = "; client_max_window_bits"

	id := identity("compression")
	register(p, id)

	for _, offer := range []string{deflate, deflate + window + "=15"} {
		if taken := handshake(p, id, offer); !strings.HasPrefix(taken, deflate) {
			p.fatalf("the offer %q: the engine takes %q", offer, taken)
		}
	}

	for _, wrong := range []string{
		"; unknown_parameter", "; client_no_context_takeover=1",
		window + "=7", window + "=16", window + "=010", window + "=abc",
		window + window + "=10",
		"; client_no_context_takeover; client_no_context_takeover",
	} {
		if taken := handshake(p, id, deflate+wrong); taken != "" {
			p.fatalf("the wrong offer %q: the engine takes %q",
				deflate+wrong, taken)
		}
	}

	offer := deflate + "; " + serverWindow + "=15"

	taken := handshake(p, id, offer)
	if taken != "" && !strings.Contains(taken, serverWindow) {
		p.fatalf("the offer %q: the answer %q has no %s",
			offer, taken, serverWindow)
	}
}

// TestWrongCompressionOffersAreDeclined checks how the engine negotiates
// WebSocket compression.
func TestWrongCompressionOffersAreDeclined(t *testing.T) {
	const text = "The CSMS (and Local Controller) SHALL support RFC 7692, " +
		"WebSocket compression"

	takesAll := fault{receive: func(string) []string {
		return []string{deflate + "; server_no_context_takeover"}
	}}

	prove(t, rule{
		version: ocpp201, source: "Part 4 section 3.3", text: text,
		check: wrongOffersAreDeclined, fault: takesAll,
	}, rule{
		version: ocpp21, source: "Part 4 section 3.4", text: text,
		check: wrongOffersAreDeclined, fault: takesAll,
	})
}

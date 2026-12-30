//go:build e2e

package strict_test

import (
	"net/http"
	"testing"
	"time"
)

// unknownIsNotFound connects a station that nobody registered.
func unknownIsNotFound(p *probe) {
	_, status, _ := dial(p, identity("unknown"), p.version)
	if status != http.StatusNotFound {
		p.fatalf("connect: got HTTP %d, want %d", status, http.StatusNotFound)
	}
}

// TestUnknownIdentityIsNotFound checks the answer to an identity that the
// engine does not know.
func TestUnknownIdentityIsNotFound(t *testing.T) {
	const text = "If the CSMS does not recognize the Charging Station " +
		"identifier in the URL path, it SHOULD send an HTTP response with " +
		"status 404 and abort the WebSocket connection"

	open := fault{path: func(p *probe) string {
		id := identity("known")
		register(p, id)

		return id
	}}

	prove(t, rule{
		version: ocpp16, source: "OCPP-J section 3.2",
		text: "If the Central System does not recognize the charge point " +
			"identifier in the URL path, it SHOULD send an HTTP response " +
			"with status 404 and abort the WebSocket connection",
		check: unknownIsNotFound, fault: open,
	}, rule{
		version: ocpp201, source: "Part 4 section 3.2", text: text,
		check: unknownIsNotFound, fault: open,
	}, rule{
		version: ocpp21, source: "Part 4 section 3.3", text: text,
		check: unknownIsNotFound, fault: open,
	})
}

// otherProtocolIsClosed offers a subprotocol that no version has.
func otherProtocolIsClosed(p *probe) {
	id := identity("protocol")
	register(p, id)

	one, status, err := dial(p, id, "ocpp9.9")
	if err != nil {
		p.fatalf("the handshake must complete, got HTTP %d: %v", status, err)
	}

	if got := one.socket.Subprotocol(); got != "" {
		p.fatalf("the engine agrees to %q", got)
	}

	select {
	case <-one.closed:
	case <-time.After(answerTime):
		p.fatalf("the connection is still open after %v", answerTime)
	}
}

// TestOtherSubprotocolIsClosed checks what happens when the engine speaks no
// subprotocol of the station.
func TestOtherSubprotocolIsClosed(t *testing.T) {
	const text = "If the CSMS does not agree to using one of the " +
		"subprotocols offered by the client, it MUST complete the " +
		"WebSocket handshake with a response without a " +
		"Sec-WebSocket-Protocol header and then immediately close the " +
		"WebSocket connection."

	prove(t, rule{
		version: ocpp16, source: "OCPP-J section 3.2",
		text: "If the Central System does not agree to using one of the " +
			"subprotocols offered by the client, it MUST complete the " +
			"WebSocket handshake with a response without a " +
			"Sec-WebSocket-Protocol header and then immediately close " +
			"the WebSocket connection.",
		check: otherProtocolIsClosed, fault: fault{offer: ocpp16},
	}, rule{
		version: ocpp201, source: "Part 4 section 3.2", text: text,
		check: otherProtocolIsClosed, fault: fault{offer: ocpp201},
	}, rule{
		version: ocpp21, source: "Part 4 section 3.3", text: text,
		check: otherProtocolIsClosed, fault: fault{offer: ocpp21},
	})
}

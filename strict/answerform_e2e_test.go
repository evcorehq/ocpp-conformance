//go:build e2e

package strict_test

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"

	decider201 "github.com/evcorehq/ocppapi/ocpp201/decider"
	messages201 "github.com/evcorehq/ocppapi/ocpp201/messages"
	decider21 "github.com/evcorehq/ocppapi/ocpp21/decider"
	messages21 "github.com/evcorehq/ocppapi/ocpp21/messages"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
)

// decided has the next answer of the CSMS to a station, in the JSON form of
// ocppapi, by the identity of the station.
var decided sync.Map

// decision fills answer with the next answer to the station. A station
// without one gets the fallback of the engine, as before.
func decision(stationID string, answer proto.Message) error {
	text, found := decided.Load(stationID)
	if !found {
		return status.Error(codes.Unimplemented, "no answer for "+stationID)
	}

	return protojson.Unmarshal([]byte(text.(string)), answer)
}

func (csms201) Authorize(
	_ context.Context, request *decider201.AuthorizeRequest,
) (*decider201.AuthorizeResponse, error) {
	answer := &messages201.AuthorizeResponse{}
	err := decision(request.GetStationId(), answer)

	return &decider201.AuthorizeResponse{Response: answer}, err
}

func (csms201) GetCertificateStatus(
	_ context.Context, request *decider201.GetCertificateStatusRequest,
) (*decider201.GetCertificateStatusResponse, error) {
	answer := &messages201.GetCertificateStatusResponse{}
	err := decision(request.GetStationId(), answer)

	return &decider201.GetCertificateStatusResponse{Response: answer}, err
}

func (csms201) Get15118EVCertificate(
	_ context.Context, request *decider201.Get15118EVCertificateRequest,
) (*decider201.Get15118EVCertificateResponse, error) {
	answer := &messages201.Get15118EVCertificateResponse{}
	err := decision(request.GetStationId(), answer)

	return &decider201.Get15118EVCertificateResponse{Response: answer}, err
}

func (csms21) Authorize(
	_ context.Context, request *decider21.AuthorizeRequest,
) (*decider21.AuthorizeResponse, error) {
	answer := &messages21.AuthorizeResponse{}
	err := decision(request.GetStationId(), answer)

	return &decider21.AuthorizeResponse{Response: answer}, err
}

func (csms21) GetCertificateStatus(
	_ context.Context, request *decider21.GetCertificateStatusRequest,
) (*decider21.GetCertificateStatusResponse, error) {
	answer := &messages21.GetCertificateStatusResponse{}
	err := decision(request.GetStationId(), answer)

	return &decider21.GetCertificateStatusResponse{Response: answer}, err
}

func (csms21) Get15118EVCertificate(
	_ context.Context, request *decider21.Get15118EVCertificateRequest,
) (*decider21.Get15118EVCertificateResponse, error) {
	answer := &messages21.Get15118EVCertificateResponse{}
	err := decision(request.GetStationId(), answer)

	return &decider21.Get15118EVCertificateResponse{Response: answer}, err
}

func (csms21) GetCertificateChainStatus(
	_ context.Context, request *decider21.GetCertificateChainStatusRequest,
) (*decider21.GetCertificateChainStatusResponse, error) {
	answer := &messages21.GetCertificateChainStatusResponse{}
	err := decision(request.GetStationId(), answer)

	return &decider21.GetCertificateChainStatusResponse{Response: answer}, err
}

func (csms21) NotifySettlement(
	_ context.Context, request *decider21.NotifySettlementRequest,
) (*decider21.NotifySettlementResponse, error) {
	answer := &messages21.NotifySettlementResponse{}
	err := decision(request.GetStationId(), answer)

	return &decider21.NotifySettlementResponse{Response: answer}, err
}

// answering is a request of the station, and how the CSMS answers it.
type answering struct {
	action, request string
	// open and end are the answer of the CSMS around the value, in the JSON
	// form of ocppapi.
	open, end string
	// right is a value in the form of the spec, and wrong one that is not.
	right, wrong string
	// named returns the name of the value in ocppapi. It is nil for a value
	// that has the same form there.
	named func(value string) string
}

// with is the answer of the CSMS with the value.
func (a answering) with(value string) string {
	if a.named != nil {
		value = a.named(value)
	}

	return a.open + value + a.end
}

// neverAnswered lets the CSMS give the right value, which must arrive, and then
// the wrong one, which must not.
func neverAnswered(given answering) func(*probe) {
	return func(p *probe) {
		one := accepted(p)

		decided.Store(one.id, given.with(given.right))

		got := one.result(given.action, given.request)
		if !strings.Contains(string(got), `"`+given.right+`"`) {
			p.fatalf("the station got another value: %s", got)
		}

		decided.Store(one.id, given.with(given.wrong))

		_, answer := one.call(given.action, given.request)
		if strings.Contains(answer.text, `"`+given.wrong+`"`) {
			p.fatalf("the station got %s", answer.text)
		}
	}
}

// answersIt is the fault of a CSMS that sends the wrong value all the same. It
// puts it in each answer after the boot that has not the right one.
func answersIt(given answering) fault {
	return fault{receive: func(text string) []string {
		if strings.HasPrefix(text, "[2,") || strings.Contains(
			text, "interval",
		) || strings.Contains(text, `"`+given.right+`"`) {
			return []string{text}
		}

		return []string{fmt.Sprintf(
			`[3,"%s",{"status":"%s"}]`, strings.Split(text, `"`)[1], given.wrong,
		)}
	}}
}

// The requests of the station.
const (
	authorizing = `{"idToken":{"idToken":"A","type":"Central"}}`
	oneHash     = `"hashAlgorithm":"SHA256","issuerNameHash":"a1",` +
		`"issuerKeyHash":"b1","serialNumber":"c1"`
	oneCertificate = `{"ocspRequestData":{` + oneHash +
		`,"responderURL":"https://example.com"}}`
)

// TestOnlyAnswersInTheirFormAreSent checks the answers of a CSMS that gives a
// value in another form than the spec. The engine must not pass it on.
func TestOnlyAnswersInTheirFormAreSent(t *testing.T) {
	// certified answers a GetCertificateStatusRequest with status Accepted.
	certified := func(wrong string) answering {
		return answering{
			action: "GetCertificateStatus", request: oneCertificate,
			open: `{"status":1,"ocspResult":"`, end: `"}`,
			right: "MA8KAQCgCjAIBgMqAwQEAQA=", wrong: wrong,
		}
	}

	var rules []rule

	for _, version := range releases2x() {
		for _, one := range []struct {
			source, text string
			given        answering
		}{
			{
				"C01.FR.17, AuthorizeResponse", `Language SHALL be ` +
					`specified as RFC-4646 tags, see: [RFC5646], ` +
					`example: US English is: "en-US".`,
				answering{
					action: "Authorize", request: authorizing,
					open: `{"idTokenInfo":{"status":1,"language1":"`,
					end:  `"}}`, right: "en-US", wrong: "en_US",
				},
			},
			{
				"M06.FR.08, no ASN.1", "The CSMS SHALL format the response " +
					"data according to OCSPResponse as defined in IETF RFC " +
					"6960, formatted according to ASN.1 [X.680].",
				certified("eA=="),
			},
			{
				"GetCertificateStatusResponse, ocspResult", "DER encoded (as " +
					"defined in IETF RFC 6960), and then base64 encoded.",
				certified("!!"),
			},
			{
				"Get15118EVCertificateResponse, exiResponse",
				"Raw CertificateInstallationRes response for the EV, Base64 " +
					"encoded.",
				answering{
					action: "Get15118EVCertificate",
					request: `{"iso15118SchemaVersion":"urn:iso:15118:2:2013:` +
						`MsgDef","action":"Install","exiRequest":"AA=="}`,
					open: `{"status":1,"exiResponse":"`, end: `"}`,
					right: "gAA=", wrong: "!!",
				},
			},
		} {
			rules = append(rules, rule{
				version: version, source: one.source, text: one.text,
				check: neverAnswered(one.given), fault: answersIt(one.given),
			})
		}
	}

	prove(t, append(rules, formedAnswers21()...)...)
}

// formedAnswers21 are the rules for the answers that only OCPP 2.1 has.
func formedAnswers21() []rule {
	const revocation = `{"certificateStatusRequests":[{"source":"CRL",` +
		`"urls":["https://example.com"],"certificateHashData":{` + oneHash +
		`}}]}`

	settled := answering{
		action: "NotifySettlement",
		request: `{"pspRef":"P","status":"Settled","settlementAmount":1,` +
			`"settlementTime":"2027-01-02T00:00:00Z"}`,
		open: `{"receiptUrl":"`, end: `"}`,
		right: "https://example.com/r", wrong: "example.com/r",
	}
	priced := answering{
		action: "Authorize", request: authorizing,
		open: `{"idTokenInfo":{"status":1},"tariff":{"tariffId":"T",` +
			`"currency":"`,
		end: `"}}`, right: "EUR", wrong: "eur",
	}
	listed := answering{
		action: "GetCertificateChainStatus", request: revocation,
		open: `{"certificateStatus":[{"source":1,` +
			`"nextUpdate":"2027-02-02T00:00:00Z","certificateHashData":{` +
			`"hashAlgorithm":1,"issuerNameHash":"a1","issuerKeyHash":"b1",` +
			`"serialNumber":"c1"},"status":"CERTIFICATE_STATUS_ENUM_TYPE_`,
		end: `"}]}`, right: "Good", wrong: "Unknown", named: strings.ToUpper,
	}

	return []rule{
		{
			version: ocpp21, source: "NotifySettlementResponse, receiptUrl",
			text:  "The receipt URL if receipt generated by CSMS.",
			check: neverAnswered(settled), fault: answersIt(settled),
		},
		{
			version: ocpp21, source: "TariffType, currency",
			text:  "Currency code according to ISO 4217",
			check: neverAnswered(priced), fault: answersIt(priced),
		},
		{
			version: ocpp21, source: "M07.FR.07",
			text: "CSMS SHALL use status = Good for this certificate in " +
				"the response.",
			check: neverAnswered(listed), fault: answersIt(listed),
		},
	}
}

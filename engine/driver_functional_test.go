//go:build !unit && !integration

package engine_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"testing"

	"github.com/evcorehq/ocpp-conformance/control"
	"github.com/evcorehq/ocpp-conformance/engine"
)

const (
	paymentSecret = "shared secret"
	payment       = `{"amount":25}`
	orderPath     = "/pay/AB12"
	evseID        = 1
	requestCount  = 2
	first         = 0
	noTime        = 0
	maxTime       = 60
	second        = 1
)

// csms records every request, and answers it with status and page.
type csms struct {
	seen   chan string
	page   string
	status int
}

func newCSMS(status int, page string) *csms {
	return &csms{
		seen: make(chan string, requestCount), page: page, status: status,
	}
}

func (c *csms) ServeHTTP(writer http.ResponseWriter, req *http.Request) {
	body, _ := io.ReadAll(req.Body)
	c.seen <- request(req.Method, req.URL.RequestURI(), string(body))

	status := http.StatusOK
	if req.Method != http.MethodGet || c.page == "" {
		status = c.status
	}

	writer.WriteHeader(status)
	_, _ = io.WriteString(writer, c.page)
}

func (c *csms) requests() []string {
	close(c.seen)

	return slices.Collect(func(yield func(string) bool) {
		for one := range c.seen {
			if !yield(one) {
				return
			}
		}
	})
}

func newDriverTarget(
	t *testing.T, api http.Handler, secret string,
) *engine.Target {
	t.Helper()

	srv := httptest.NewServer(api)
	t.Cleanup(srv.Close)

	target, err := engine.New(engine.Config{
		Administration:   newAdministration(nil),
		HTTPClient:       srv.Client(),
		ReferenceCSMSURL: srv.URL,
		WebPaymentSecret: secret,
		CommandDone:      nil,
		CommandWait:      engine.DefaultCommandWait,
	})
	if err != nil {
		t.Fatal(err)
	}

	return target
}

func scan(fault string) control.QRCode {
	return control.QRCode{
		EVSEID:    evseID,
		Fault:     fault,
		MaxEnergy: "",
		MaxCost:   "",
		MaxTime:   noTime,
	}
}

// operations are the three operations with one request, with that request.
func operations(t *testing.T) map[string]func(*engine.Target) error {
	t.Helper()

	return map[string]func(*engine.Target) error{
		request(http.MethodPut, "/stations/CP%2F01/transaction-limit",
			payment): func(target *engine.Target) error {
			return target.LimitTransaction(
				t.Context(), slashedID, json.RawMessage(payment))
		},
		request(http.MethodPut, "/stations/CP%2F01/charging-profiles",
			`{"provide":true}`): func(target *engine.Target) error {
			return target.ProvideChargingProfiles(
				t.Context(), slashedID, true)
		},
		request(http.MethodPost, "/stations/CP%2F01/payments",
			payment): func(target *engine.Target) error {
			return target.Pay(
				t.Context(), slashedID, json.RawMessage(payment))
		},
	}
}

func TestDriverOperations(t *testing.T) {
	t.Parallel()

	for want, operation := range operations(t) {
		api := newCSMS(http.StatusOK, "")

		err := operation(newDriverTarget(t, api, ""))
		if err != nil {
			t.Fatal(err)
		}

		if got := api.requests(); !slices.Equal(got, []string{want}) {
			t.Errorf("requests = %v, want %s", got, want)
		}

		err = operation(newDriverTarget(
			t, newCSMS(http.StatusBadRequest, ""), ""))
		if !errors.Is(err, control.ErrCSMSRefused) {
			t.Errorf(errFmt, err, control.ErrCSMSRefused)
		}
	}
}

// ScanQRCode opens the page of the code, and pushes its button.
func TestScanQRCode(t *testing.T) {
	t.Parallel()

	api := newCSMS(http.StatusOK,
		`<form method="post" action="`+orderPath+`">`)
	code := control.QRCode{
		EVSEID: evseID, Fault: "",
		MaxEnergy: "5000", MaxCost: "12.5", MaxTime: maxTime,
	}

	err := newDriverTarget(t, api, paymentSecret).
		ScanQRCode(t.Context(), slashedID, code)
	if err != nil {
		t.Fatal(err)
	}

	got := api.requests()
	page := regexp.MustCompile(`^GET /pay/CP%2F01/1/[0-9A-Za-z]{8}/1` +
		regexp.QuoteMeta("?maxcost=12.5&maxenergy=5000&maxtime=60"))

	if len(got) != requestCount || !page.MatchString(got[first]) ||
		got[second] != request(http.MethodPost, orderPath, "") {
		t.Errorf("requests = %q, want the page and the order", got)
	}
}

// A page without a button is the answer to a code that the CSMS refuses, so
// there is no order.
func TestScanQRCodeRefused(t *testing.T) {
	t.Parallel()

	passwords := map[string]string{}

	for _, fault := range []string{
		"", control.QRCodeFaultWrongTOTP, control.QRCodeFaultNoStation,
	} {
		api := newCSMS(http.StatusNotFound, "")

		err := newDriverTarget(t, api, paymentSecret).
			ScanQRCode(t.Context(), stationID, scan(fault))
		if err != nil {
			t.Fatal(err)
		}

		got := api.requests()
		if len(got) != evseID {
			t.Fatalf("%s: requests = %q, want the page alone", fault, got)
		}

		passwords[fault] = got[first]
	}

	if passwords[""] == passwords[control.QRCodeFaultWrongTOTP] {
		t.Error("the wrong password is the right one")
	}

	noStation := regexp.MustCompile(`^GET /pay/1/[0-9A-Za-z]{8}/1`)
	if !noStation.MatchString(passwords[control.QRCodeFaultNoStation]) {
		t.Errorf("address = %s, want one without a station",
			passwords[control.QRCodeFaultNoStation])
	}
}

func TestScanQRCodeErrors(t *testing.T) {
	t.Parallel()

	form := fmt.Sprintf(`<form action="%s">`, orderPath)

	for name, test := range map[string]struct {
		want   error
		secret string
		page   string
		status int
	}{
		"no secret": {control.ErrNotSupported, "", form, http.StatusOK},
		"page fails": {
			control.ErrCSMSRefused, paymentSecret, "",
			http.StatusInternalServerError,
		},
		"order fails": {
			control.ErrCSMSRefused, paymentSecret, form, http.StatusConflict,
		},
	} {
		err := newDriverTarget(t, newCSMS(test.status, test.page), test.secret).
			ScanQRCode(t.Context(), stationID, scan(""))
		if !errors.Is(err, test.want) {
			t.Errorf("%s: "+errFmt, name, err, test.want)
		}
	}
}

func TestScanQRCodeUnavailable(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.NotFoundHandler())
	srv.Close()

	target, err := engine.New(engine.Config{
		Administration: newAdministration(nil), HTTPClient: nil,
		CommandDone: nil, ReferenceCSMSURL: srv.URL,
		WebPaymentSecret: paymentSecret, CommandWait: engine.DefaultCommandWait,
	})
	if err != nil {
		t.Fatal(err)
	}

	err = target.ScanQRCode(t.Context(), stationID, scan(""))
	if !errors.Is(err, control.ErrCSMSUnavailable) {
		t.Errorf(errFmt, err, control.ErrCSMSUnavailable)
	}

	if _, ok := errors.AsType[*url.Error](err); !ok {
		t.Errorf("error = %v, want the cause in it", err)
	}
}

// The members of the account go next to the status.
func TestProvisionIDTokenAccount(t *testing.T) {
	t.Parallel()

	const currency = "currency"

	api := newAPI(http.StatusOK)
	token := statusOnly(statusAccepted)
	token.Account = json.RawMessage(`{"` + currency + `":"EUR"}`)

	err := newTarget(t, api).ProvisionIDToken(t.Context(), tagPlain, token)
	if err != nil {
		t.Fatal(err)
	}

	if api.body[currency] != "EUR" || api.body[stateField] != statusAccepted {
		t.Errorf("body = %v, want the account and the status", api.body)
	}

	token.Account = json.RawMessage(`[]`)

	err = newTarget(t, api).ProvisionIDToken(t.Context(), tagPlain, token)
	if err == nil {
		t.Error("error = nil, want one for an account that is no object")
	}
}

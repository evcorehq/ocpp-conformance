//go:build !unit && !integration

package control_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"testing"

	"github.com/evcorehq/ocpp-conformance/control"
)

const (
	pathLimit    = pathStation + "/transaction-limit"
	pathProfiles = pathStation + "/charging-profiles"
	pathPayments = pathStation + "/payments"
	pathScans    = pathStation + "/qr-code-scans"
	object       = `{"maxCost":10}`
	bodyScan     = `{"evseId":1}`
)

func (f *fakeTarget) record(method, station, payload string) error {
	f.calls = append(f.calls, call{
		method: method, station: station, payload: payload,
		station2: nil, boot: nil, token: nil, idTag: "", action: "",
	})

	return f.err
}

func (f *fakeTarget) LimitTransaction(
	_ context.Context, station string, limit json.RawMessage,
) error {
	return f.record("LimitTransaction", station, string(limit))
}

func (f *fakeTarget) ProvideChargingProfiles(
	_ context.Context, station string, provide bool,
) error {
	return f.record(
		"ProvideChargingProfiles", station, strconv.FormatBool(provide))
}

func (f *fakeTarget) Pay(
	_ context.Context, station string, payment json.RawMessage,
) error {
	return f.record("Pay", station, string(payment))
}

func (f *fakeTarget) ScanQRCode(
	_ context.Context, station string, code control.QRCode,
) error {
	return f.record("ScanQRCode", station, fmt.Sprintf("%d %s %s %s %d",
		code.EVSEID, code.Fault, code.MaxEnergy, code.MaxCost, code.MaxTime))
}

// driverRequest is one request of OCPP 2.1, with what the Target gets.
type driverRequest struct {
	method, path, body string
	want, payload      string
	status             int
}

func driverRequests() []driverRequest {
	return []driverRequest{
		{
			http.MethodPut, pathLimit, object,
			"LimitTransaction", object, http.StatusNoContent,
		},
		{
			http.MethodPut, pathProfiles, `{"provide":false}`,
			"ProvideChargingProfiles", "false", http.StatusNoContent,
		},
		{
			http.MethodPost, pathPayments, object,
			"Pay", object, http.StatusAccepted,
		},
		{
			http.MethodPost, pathScans,
			`{"evseId":1,"fault":"wrong-totp","maxEnergy":5000,` +
				`"maxCost":12.5,"maxTime":60}`,
			"ScanQRCode", "1 wrong-totp 5000 12.5 60", http.StatusAccepted,
		},
	}
}

func TestDriverRequests(t *testing.T) {
	t.Parallel()

	for _, test := range driverRequests() {
		target := newFakeTarget(nil)
		handler := control.NewHandler(target, "")

		got := serve(t, handler, test.method, test.path, test.body)
		if got.code != test.status || len(target.calls) != wantOneCall {
			t.Fatalf("%s: status = %d, calls = %+v; want %d and one call",
				test.path, got.code, target.calls, test.status)
		}

		sent := target.calls[firstCall]
		if sent.method != test.want || sent.station != stationID ||
			sent.payload != test.payload {
			t.Errorf("%s: call = %+v, want %s %s",
				test.path, sent, test.want, test.payload)
		}
	}
}

// The Target's refusal is the answer.
func TestDriverRequestsNotSupported(t *testing.T) {
	t.Parallel()

	for _, test := range driverRequests() {
		handler := control.NewHandler(
			newFakeTarget(control.ErrNotSupported), "")

		got := serve(t, handler, test.method, test.path, test.body)
		if got.code != http.StatusNotImplemented {
			t.Errorf("%s: status = %d, want 501", test.path, got.code)
		}
	}
}

func TestDriverRequestsInvalid(t *testing.T) {
	t.Parallel()

	for _, test := range []struct{ method, path, body string }{
		{http.MethodPut, pathLimit, `[]`},
		{http.MethodPut, pathProfiles, `{}`},
		{http.MethodPut, pathProfiles, `{"provide":"yes"}`},
		{http.MethodPost, pathPayments, `1`},
		{http.MethodPost, pathScans, `{}`},
		{http.MethodPost, pathScans, `{"evseId":1,"fault":"other"}`},
		{http.MethodPost, pathScans, `{"evseId":1,"unknown":true}`},
	} {
		target := newFakeTarget(nil)

		got := serve(t, control.NewHandler(target, ""),
			test.method, test.path, test.body)
		if got.code != http.StatusBadRequest || got.Error != codeInvalid ||
			len(target.calls) != noCalls {
			t.Errorf("%s %s: status = %d %s, want 400 and no call",
				test.path, test.body, got.code, got.Error)
		}
	}
}

// The account of a driver goes to the Target as it came.
func TestProvisionIDTokenAccount(t *testing.T) {
	t.Parallel()

	const account = `{"currency":"EUR"}`

	target := newFakeTarget(nil)

	got := serve(t, control.NewHandler(target, ""), http.MethodPut, pathToken,
		`{"status":"Accepted","type":"Central","account":`+account+`}`)
	if got.code != http.StatusNoContent {
		t.Fatalf(want204, got.code)
	}

	if sent := target.calls[firstCall].token; string(sent.Account) != account {
		t.Errorf("account = %s, want %s", sent.Account, account)
	}
}

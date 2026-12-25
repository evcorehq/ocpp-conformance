package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"time"

	"github.com/evcorehq/ocpp-conformance/control"
)

// actionStart is the message that a payment makes the CSMS send.
const actionStart = "RequestStartTransaction"

// noLimit is the MaxTime of a code without that limit.
const noLimit = 0

// orderForm finds the address that the button of the payment page posts to.
var orderForm = regexp.MustCompile(`action="(/pay/[0-9A-Za-z]+)"`)

// LimitTransaction sets the limit in the reference CSMS:
// PUT /stations/{id}/transaction-limit.
func (t *Target) LimitTransaction(
	ctx context.Context,
	stationID string,
	limit json.RawMessage,
) error {
	return t.send(ctx, http.MethodPut,
		t.station(stationID, "transaction-limit"), limit, storeError)
}

// ProvideChargingProfiles turns the charging profiles of the reference CSMS on
// or off: PUT /stations/{id}/charging-profiles.
func (t *Target) ProvideChargingProfiles(
	ctx context.Context,
	stationID string,
	provide bool,
) error {
	return t.send(ctx, http.MethodPut,
		t.station(stationID, "charging-profiles"),
		fmt.Appendf(nil, `{"provide":%t}`, provide), storeError)
}

// Pay pays at the terminal route of the reference CSMS:
// POST /stations/{id}/payments. That route answers after the station, so Pay
// waits as [Target.SendCommand] does.
func (t *Target) Pay(
	ctx context.Context,
	stationID string,
	payment json.RawMessage,
) error {
	return t.inBackground(ctx, stationID, actionStart,
		func(ctx context.Context) error {
			return t.send(ctx, http.MethodPost,
				t.station(stationID, "payments"), payment, storeError)
		})
}

// ScanQRCode does what the phone of a driver does: it opens the address of the
// QR code, and pushes the button of the page that it gets. For a code that the
// CSMS refuses there is no button, and ScanQRCode returns nil.
func (t *Target) ScanQRCode(
	ctx context.Context,
	stationID string,
	code control.QRCode,
) error {
	if t.secret == "" {
		return fmt.Errorf("%w: the adapter has no web payment secret",
			control.ErrNotSupported)
	}

	page, err := t.open(ctx, t.qrCodeURL(stationID, code))
	if err != nil {
		return err
	}

	form := orderForm.FindSubmatch(page)
	if form == nil {
		return nil
	}

	order := t.base + string(form[len(form)-last])

	return t.inBackground(ctx, stationID, actionStart,
		func(ctx context.Context) error {
			return t.send(ctx, http.MethodPost, order, nil, pageError)
		})
}

// station returns the address of a resource of the station.
func (t *Target) station(stationID, resource string) string {
	return t.base + "/stations/" + url.PathEscape(stationID) + "/" + resource
}

// qrCodeURL returns the address in the QR code of an EVSE (use case C25,
// C25.FR.04 to C25.FR.06): /pay/<station>/<evse>/<password>/<version>.
func (t *Target) qrCodeURL(stationID string, code control.QRCode) string {
	password := totp(t.secret, time.Now())
	path := "/" + url.PathEscape(stationID)

	switch code.Fault {
	case control.QRCodeFaultWrongTOTP:
		password = totp(t.secret+" is wrong", time.Now())
	case control.QRCodeFaultNoStation:
		path = ""
	default:
	}

	query := url.Values{}
	if code.MaxEnergy != "" {
		query.Set("maxenergy", code.MaxEnergy.String())
	}

	if code.MaxCost != "" {
		query.Set("maxcost", code.MaxCost.String())
	}

	if code.MaxTime > noLimit {
		query.Set("maxtime", strconv.Itoa(code.MaxTime))
	}

	return fmt.Sprintf("%s/pay%s/%d/%s/1?%s",
		t.base, path, code.EVSEID, password, query.Encode())
}

// open returns the page at an address. A page that says that the code is not
// valid is a page too.
func (t *Target) open(ctx context.Context, address string) ([]byte, error) {
	req, err := http.NewRequestWithContext(
		ctx, http.MethodGet, address, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("%w: open the page of the QR code: %w",
			control.ErrCSMSUnavailable, err)
	}

	resp, err := t.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: open the page of the QR code: %w",
			control.ErrCSMSUnavailable, err)
	}
	defer resp.Body.Close() //nolint:errcheck // the body is read below

	page, err := io.ReadAll(io.LimitReader(resp.Body, maxAnswerBytes))
	if err != nil {
		return nil, fmt.Errorf("%w: read the page of the QR code: %w",
			control.ErrCSMSUnavailable, err)
	}

	if resp.StatusCode != http.StatusOK &&
		resp.StatusCode != http.StatusNotFound {
		return nil, fmt.Errorf("%w: the page of the QR code has status %d",
			control.ErrCSMSRefused, resp.StatusCode)
	}

	return page, nil
}

// pageError maps the status of the page after the button to the control errors.
// The text of the page says nothing more, so it stays out.
func pageError(status int, _ []byte) error {
	if status == http.StatusOK {
		return nil
	}

	return fmt.Errorf("%w: status %d", control.ErrCSMSRefused, status)
}

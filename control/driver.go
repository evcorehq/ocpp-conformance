package control

import (
	"errors"
	"net/http"
	"slices"
)

// Errors of the requests of OCPP 2.1.
var (
	// errNoProvide is the answer to a request that does not say whether the
	// CSMS gives charging profiles.
	errNoProvide = errors.New("provide: is required")
	// errEVSEID is the answer to a QR code without an EVSE.
	errEVSEID = errors.New("evseId: must be greater than 0")
	// errFault is the answer to an unknown fault of a QR code.
	errFault = errors.New("fault: must be " + QRCodeFaultWrongTOTP + " or " +
		QRCodeFaultNoStation)
)

// minEVSEID is the lowest id of an EVSE.
const minEVSEID = 1

func (h *handler) limitTransaction(
	writer http.ResponseWriter,
	req *http.Request,
) {
	limit, ok := readObject(writer, req)
	if !ok {
		return
	}

	err := h.target.LimitTransaction(
		req.Context(), req.PathValue(paramStationID), limit)
	writeResult(writer, http.StatusNoContent, err)
}

type chargingProfilesBody struct {
	Provide *bool `json:"provide"`
}

func (h *handler) provideChargingProfiles(
	writer http.ResponseWriter,
	req *http.Request,
) {
	var body chargingProfilesBody
	if !readJSON(writer, req, &body) {
		return
	}

	if body.Provide == nil {
		writeError(writer, http.StatusBadRequest, codeInvalidRequest,
			errNoProvide.Error())

		return
	}

	err := h.target.ProvideChargingProfiles(
		req.Context(), req.PathValue(paramStationID), *body.Provide)
	writeResult(writer, http.StatusNoContent, err)
}

func (h *handler) pay(writer http.ResponseWriter, req *http.Request) {
	payment, ok := readObject(writer, req)
	if !ok {
		return
	}

	err := h.target.Pay(
		req.Context(), req.PathValue(paramStationID), payment)
	writeResult(writer, http.StatusAccepted, err)
}

func (h *handler) scanQRCode(writer http.ResponseWriter, req *http.Request) {
	var code QRCode
	if !readJSON(writer, req, &code) {
		return
	}

	err := checkQRCode(code)
	if err != nil {
		writeError(writer, http.StatusBadRequest, codeInvalidRequest,
			err.Error())

		return
	}

	err = h.target.ScanQRCode(
		req.Context(), req.PathValue(paramStationID), code)
	writeResult(writer, http.StatusAccepted, err)
}

// checkQRCode checks the values of a QR code that are not numbers of the CSMS.
func checkQRCode(code QRCode) error {
	if code.EVSEID < minEVSEID {
		return errEVSEID
	}

	faults := []string{"", QRCodeFaultWrongTOTP, QRCodeFaultNoStation}
	if !slices.Contains(faults, code.Fault) {
		return errFault
	}

	return nil
}

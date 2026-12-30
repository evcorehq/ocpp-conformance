//go:build e2e

package strict_test

import "testing"

// refuses checks the error code of the answer to a wrong CALL.
func refuses(action, payload, code string) func(*probe) {
	return func(p *probe) { accepted(p).refused(action, payload, code) }
}

// TestUnknownActionIsNotImplemented checks the error of an unknown action.
func TestUnknownActionIsNotImplemented(t *testing.T) {
	const (
		code = "NotImplemented"
		text = "NotImplemented | Requested Action is not known by receiver"
	)

	check, wrong := refuses("NoSuchAction", "{}", code),
		replace(code, "NotSupported")

	prove(t, rule{
		version: ocpp16, source: "OCPP-J table 7", text: text,
		check: check, fault: wrong,
	}, rule{
		version: ocpp201, source: "Part 4 section 4.3", text: text,
		check: check, fault: wrong,
	}, rule{
		version: ocpp21, source: "Part 4 section 4.3", text: text,
		check: check, fault: wrong,
	})
}

// TestWrongTypeIsTypeConstraintViolation checks the error of a number in the
// place of a text.
func TestWrongTypeIsTypeConstraintViolation(t *testing.T) {
	const (
		code = "TypeConstraintViolation"
		text = "TypeConstraintViolation | Payload for Action is " +
			"syntactically correct but at least one of the fields " +
			"violates data type constraints"
	)

	check, wrong := refuses("BootNotification",
		`{"reason":"PowerUp","chargingStation":{"vendorName":12,"model":"M"}}`,
		code), replace(code, "GenericError")

	prove(t, rule{
		version: ocpp16, source: "OCPP-J table 7", text: text,
		check: refuses("BootNotification",
			`{"chargePointVendor":12,"chargePointModel":"M"}`, code),
		fault: wrong,
	}, rule{
		version: ocpp201, source: "Part 4 section 4.3", text: text,
		check: check, fault: wrong,
	}, rule{
		version: ocpp21, source: "Part 4 section 4.3", text: text,
		check: check, fault: wrong,
	})
}

// TestMissingFieldIsOccurrenceConstraintViolation checks the error of a
// required field that is absent. OCPP 1.6 writes the code with one r, and its
// errata (item 5.1) keeps it so.
func TestMissingFieldIsOccurrenceConstraintViolation(t *testing.T) {
	const (
		code = "OccurrenceConstraintViolation"
		text = "OccurrenceConstraintViolation | Payload for Action is " +
			"syntactically correct but at least one of the fields " +
			"violates occurrence constraints"
		code16 = "OccurenceConstraintViolation"
	)

	check, wrong := refuses("BootNotification", `{"reason":"PowerUp"}`, code),
		replace(code, code16)

	prove(t, rule{
		version: ocpp16, source: "OCPP-J table 7",
		text: "OccurenceConstraintViolation | Payload for Action is " +
			"syntactically correct but at least one of the fields " +
			"violates occurence constraints",
		check: refuses("BootNotification", `{"chargePointModel":"M"}`, code16),
		fault: replace(code16, code),
	}, rule{
		version: ocpp201, source: "Part 4 section 4.3", text: text,
		check: check, fault: wrong,
	}, rule{
		version: ocpp21, source: "Part 4 section 4.3", text: text,
		check: check, fault: wrong,
	})
}

// TestWrongValueIsPropertyConstraintViolation checks the error of a value
// that an enumeration does not have.
func TestWrongValueIsPropertyConstraintViolation(t *testing.T) {
	const (
		code = "PropertyConstraintViolation"
		text = "PropertyConstraintViolation | Payload is syntactically " +
			"correct but at least one field contains an invalid value"
	)

	check, wrong := refuses("BootNotification",
		`{"reason":"Nope","chargingStation":{"vendorName":"V","model":"M"}}`,
		code), replace(code, "GenericError")

	prove(t, rule{
		version: ocpp16, source: "OCPP-J table 7", text: text,
		check: refuses("StatusNotification",
			`{"connectorId":1,"errorCode":"NoError","status":"Nope"}`, code),
		fault: wrong,
	}, rule{
		version: ocpp201, source: "Part 4 section 4.3", text: text,
		check: check, fault: wrong,
	}, rule{
		version: ocpp21, source: "Part 4 section 4.3", text: text,
		check: check, fault: wrong,
	})
}

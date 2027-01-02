//go:build e2e

package strict_test

import "testing"

// formed is a command with a value that the spec gives a form, and a value of
// another form.
type formed struct {
	versions        []string
	source, text    string
	command, action string
	open, end       string
	right, wrong    string
}

// TestOnlyValuesInTheirFormAreSent gives the engine a value in the form of the
// spec, which must arrive, and then one in another form, which must not.
func TestOnlyValuesInTheirFormAreSent(t *testing.T) {
	var rules []rule

	for _, one := range append(formedValues(), formedPrices()...) {
		command := forbidden{
			command: one.command, action: one.action, answer: statusAccepted,
			allowed: one.open + one.right + one.end,
			payload: one.open + one.wrong + one.end,
			holds:   one.right,
		}

		for _, version := range one.versions {
			rules = append(rules, rule{
				version: version, source: one.source, text: one.text,
				check: neverSent(command), fault: sendsIt(command),
			})
		}
	}

	prove(t, rules...)
}

// formedValues are the URLs, the URIs and the base64 texts.
func formedValues() []formed {
	const (
		display = "SetDisplayMessage"
		network = "SetNetworkProfile"
		update  = "UpdateFirmware"

		address = "URL of the CSMS(s) that this Charging Station " +
			"communicates with"
		profile = `{"configurationSlot":1,"connectionData":{` +
			`"ocppInterface":"Wired0","ocppTransport":"JSON",` +
			`"messageTimeout":30,"ocppVersion":"OCPP20","securityProfile":`
		connection = profile + `2,"ocppCsmsUrl":"`
		plain      = profile + `1,"ocppCsmsUrl":"`
		firmware   = `{"requestId":1,"firmware":{` +
			`"location":"https://example.com/fw",` +
			`"retrieveDateTime":"2027-01-02T00:00:00Z",` +
			`"signingCertificate":` + pemCertificate + `,"signature":"`
		signature = "Base64 encoded firmware signature."
		needsURL  = "To initiate a WebSocket connection, the Charging " +
			"Station needs a URL ([RFC3986]) to connect to."
	)

	return []formed{
		{
			versions: releases2x(), source: "MessageFormatEnumType, URI",
			text: "Message content is URI that Charging Station should " +
				"download and use to display.",
			command: display, action: display,
			open: `{"message":{"id":1,"priority":"AlwaysFront","message":{` +
				`"format":"URI","content":"`,
			right: "https://example.com/a.html", wrong: "Hi", end: `"}}}`,
		},
		{
			versions: releases2x(),
			source:   "NetworkConnectionProfileType, ocppCsmsUrl",
			text:     address,
			command:  network, action: network, open: connection,
			right: "wss://csms.example.com/ocpp",
			wrong: "csms.example.com/ocpp", end: `"}}`,
		},
		{
			versions: releases2x(),
			source:   "Part 4 section 3.1.1, no host",
			text:     needsURL,
			command:  network, action: network, open: connection,
			right: "wss://[2001:db8::1]:8080/ocpp",
			wrong: "wss:///ocpp", end: `"}}`,
		},
		{
			versions: releases2x(),
			source:   "Part 4 section 3.1.1, port",
			text:     needsURL,
			command:  network, action: network, open: connection,
			right: "wss://csms.example.com:8443/ocpp",
			wrong: "wss://csms.example.com:notaport/ocpp", end: `"}}`,
		},
		{
			versions: releases2x(),
			source:   "Part 4 section 3.1.1, characters",
			text:     needsURL,
			command:  network, action: network, open: connection,
			right: "wss://csms.example.com/charging%20stations",
			wrong: "wss://csms.example.com/charging stations", end: `"}}`,
		},
		{
			versions: releases2x(), source: "Part 4 section 3.1.1, ws",
			text: `This OCPP-J endpoint URL can be any URL with a "ws" or ` +
				`"wss" scheme.`,
			command: network, action: network, open: plain,
			right: "ws://[2001:db8::1]:8080/ocpp",
			wrong: "http://[2001:db8::1]:8080/ocpp", end: `"}}`,
		},
		{
			versions: releases2x(), source: "Part 4 section 3.1.1",
			text: `This OCPP-J endpoint URL can be any URL with a "ws" or ` +
				`"wss" scheme.`,
			command: network, action: network, open: connection,
			right: "WSS://csms.example.com:443/ocpp",
			wrong: "https://csms.example.com/ocpp", end: `"}}`,
		},
		{
			versions: releases2x(), source: "FirmwareType, signature",
			text: signature, command: update, action: update,
			open: firmware, right: "c2ln", wrong: "!!", end: `"}}`,
		},
		{
			versions: []string{ocpp16}, source: "FirmwareType, signature",
			text: signature, command: update, action: "SignedUpdateFirmware",
			open: firmware, right: "c2ln", wrong: "!!", end: `"}}`,
		},
	}
}

// formedPrices are the values of the tariffs and the prices of OCPP 2.1.
func formedPrices() []formed {
	const (
		tariff   = `"tariff":{"tariffId":"T","currency":"`
		byTariff = "TariffType, currency"
		code     = "Currency code according to ISO 4217"

		first  = "SetDefaultTariff"
		change = "ChangeTransactionTariff"
		set    = "SetChargingProfile"

		begin = `{"evseId":1,"chargingProfile":{"id":1,"stackLevel":0,` +
			`"chargingProfilePurpose":`
		anySession  = begin + `"TxDefaultProfile",`
		thisSession = begin + `"TxProfile","transactionId":"T1",`
		schedule    = `"chargingProfileKind":"Absolute",` +
			`"chargingSchedule":[{"id":1,` +
			`"startSchedule":"2027-01-02T00:00:00Z","chargingRateUnit":"W",` +
			`"chargingSchedulePeriod":[{"startPeriod":0,"limit":1000}],`
		price = schedule + `"absolutePriceSchedule":{` +
			`"timeAnchor":"2027-01-02T00:00:00Z","priceScheduleID":1,` +
			`"priceRuleStacks":[{"duration":60,"priceRule":[{` +
			`"energyFee":{"exponent":0,"value":1},` +
			`"powerRangeStart":{"exponent":0,"value":0}}]}],`
		prices    = anySession + price
		currency  = `"currency":"EUR"`
		language  = `"language":"en"`
		algorithm = `"priceAlgorithm":"urn:example:power"`
		closed    = `"}}]}}`
	)

	only21 := []string{ocpp21}

	return []formed{
		{
			versions: only21, source: byTariff + ", " + first, text: code,
			command: first, action: first, open: `{"evseId":1,` + tariff,
			right: "EUR", wrong: "eur", end: `"}}`,
		},
		{
			versions: only21, source: byTariff + ", " + change, text: code,
			command: change, action: change,
			open:  `{"transactionId":"T1",` + tariff,
			right: "EUR", wrong: "EU", end: `"}}`,
		},
		{
			versions: only21, source: "AbsolutePriceScheduleType, currency",
			text:    "Currency according to ISO 4217.",
			command: set, action: set,
			open:  prices + language + `,` + algorithm + `,"currency":"`,
			right: "EUR", wrong: "eur", end: closed,
		},
		{
			versions: only21, source: "AbsolutePriceScheduleType, language",
			text: "String that indicates what language is used for the " +
				"human readable strings in the price schedule. Based on " +
				"ISO 639.",
			command: set, action: set,
			open:  prices + currency + `,` + algorithm + `,"language":"`,
			right: "eng", wrong: "en_US", end: closed,
		},
		{
			versions: only21,
			source:   "AbsolutePriceScheduleType, priceAlgorithm",
			text: "A string in URN notation which shall uniquely identify " +
				"an algorithm",
			command: set, action: set,
			open:  prices + currency + `,` + language + `,"priceAlgorithm":"`,
			right: "urn:example:power", wrong: "power", end: closed,
		},
		{
			versions: only21, source: "ChargingScheduleType, digestValue",
			text:    "Base64 encoded hash",
			command: set, action: set,
			open:  anySession + schedule + `"digestValue":"`,
			right: "X3IAXoHE7L1ao1iOgOPa8N8GjODPVjiURQigFl/qYJo=", wrong: "!!", end: `"}]}}`,
		},
		{
			versions: only21, source: "K17.FR.19",
			text: "The CSMS SHALL send a SetChargingProfileRequest with " +
				"chargingProfilePurpose = TxProfile and a transactionId and " +
				"one chargingSchedule element with one or more " +
				"chargingSchedulePeriods, and optionally an " +
				"absolutePriceSchedule or priceLevelSchedule element",
			command: set, action: set,
			open:  thisSession + price + currency + `,` + language + `,"priceAlgorithm":"`,
			right: "urn:example:power",
			wrong: `urn:example:power"},"priceLevelSchedule":{` +
				`"timeAnchor":"2027-01-02T00:00:00Z","priceScheduleId":1,` +
				`"numberOfPriceLevels":1,"priceLevelScheduleEntries":[{` +
				`"duration":60,"priceLevel":1}],` +
				`"priceScheduleDescription":"levels`,
			end: closed,
		},
	}
}

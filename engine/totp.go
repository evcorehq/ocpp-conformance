package engine

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"time"
)

// The parameters of the one-time password in a QR code. They are the ones of
// the reference CSMS (component WebPaymentsCtrlr, ValidityTime and Length).
const (
	totpValiditySeconds = 30
	totpLength          = 8
	totpCharacters      = "0123456789abcdefghijklmnopqrstuvwxyz" +
		"ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	totpOffsetMask = 0x0F
	last           = 1
)

// totp returns the one-time password that a station shows in its QR code at a
// moment (OCPP 2.1 Part 2, use case C25, the TOTP algorithm of version 1). It
// is the station's side, so it shares no code with the reference CSMS.
func totp(secret string, moment time.Time) string {
	hash := hmac.New(sha256.New, []byte(secret))
	// A hash never returns an error, and int64 has a fixed size.
	_ = binary.Write(hash, binary.BigEndian,
		moment.Unix()/totpValiditySeconds)
	sum := hash.Sum(nil)

	offset := int(sum[len(sum)-last] & totpOffsetMask)
	password := make([]byte, totpLength)

	for index := range password {
		value := int(sum[(offset+index)%len(sum)])
		password[index] = totpCharacters[value%len(totpCharacters)]
	}

	return string(password)
}

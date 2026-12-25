//go:build !functional && !integration

package engine

import (
	"testing"
	"time"
)

// The password changes with the period and with the secret (OCPP 2.1 Part 2,
// use case C25).
func TestTOTP(t *testing.T) {
	t.Parallel()

	const secret = "secret"

	start := time.Unix(totpValiditySeconds, noLimit)
	password := totp(secret, start)

	if len(password) != totpLength {
		t.Errorf("password = %s, want %d characters", password, totpLength)
	}

	sameTime := start.Add((totpValiditySeconds - last) * time.Second)
	if totp(secret, sameTime) != password {
		t.Error("the password changed within its period")
	}

	nextTime := start.Add(totpValiditySeconds * time.Second)
	if totp(secret, nextTime) == password {
		t.Error("the password is the same in the next period")
	}

	if totp("other", start) == password {
		t.Error("the password is the same with another secret")
	}
}

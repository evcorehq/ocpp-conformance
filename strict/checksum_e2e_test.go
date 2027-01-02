//go:build e2e

package strict_test

import "testing"

// TestOnlyMD5ChecksumsAreSent checks the two requests with the checksum of a
// firmware. It gives the engine a checksum of 32 hexadecimal digits, which must
// arrive, and then one that is shorter or has another letter, which must not.
func TestOnlyMD5ChecksumsAreSent(t *testing.T) {
	const (
		text = "The MD5 checksum over the entire firmware file as a " +
			"hexadecimal string of length 32."
		publish = `{"requestId":1,"location":"https://example.com/fw",` +
			`"checksum":`
	)

	var rules []rule

	for _, each := range []struct{ version, publish, unpublish string }{
		{ocpp201, "section 1.41.1", "section 1.63.1"},
		{ocpp21, "section 1.60.1", "section 1.87.1"},
	} {
		for name, last := range map[string]string{
			"31 digits": "", "a letter that is no digit": "g",
		} {
			for _, one := range []struct {
				section string
				command forbidden
			}{
				{each.publish, checksumIn(
					"PublishFirmware", publish, last, statusAccepted,
				)},
				{each.unpublish, checksumIn(
					"UnpublishFirmware", `{"checksum":`, last,
					`{"status":"Unpublished"}`,
				)},
			} {
				rules = append(rules, rule{
					version: each.version,
					source:  "Part 2 " + one.section + ", checksum, " + name,
					text:    text,
					check:   neverSent(one.command), fault: sendsIt(one.command),
				})
			}
		}
	}

	prove(t, rules...)
}

// checksumIn is a command with an MD5 checksum after open, and the same command
// with a checksum that ends in last instead of its last digit.
func checksumIn(command, open, last, answer string) forbidden {
	const digits = "d41d8cd98f00b204e9800998ecf8427"

	return forbidden{
		command: command, action: command,
		allowed: open + `"` + digits + `e"}`,
		payload: open + `"` + digits + last + `"}`,
		answer:  answer, holds: digits + "e",
	}
}

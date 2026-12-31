//go:build e2e

package strict_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
)

// The subprotocols of OCPP-J, which also name the OCPP version of a rule.
const (
	ocpp16  = "ocpp1.6"
	ocpp201 = "ocpp2.0.1"
	ocpp21  = "ocpp2.1"
)

// specFiles are the files of github.com/aasanchez/ocpp.md for each version.
var specFiles = map[string]string{
	ocpp16: "OCPP16.md", ocpp201: "OCPP201.md", ocpp21: "OCPP21.md",
}

// rule is one rule of the spec, with the check that proves it.
type rule struct {
	// version is the subprotocol of the station.
	version string
	// source is the section, table or requirement id of the rule.
	source string
	// text is the rule, copied word for word from the spec.
	text string
	// check talks to the engine as a station and fails when the engine
	// breaks the rule.
	check func(*probe)
	// fault makes the conversation wrong, so that check must fail.
	fault fault
}

// fault is the behaviour of a CSMS that breaks a rule. One field is set.
type fault struct {
	// receive changes the frames that reach the station. It returns the
	// frames that the station reads in place of the one from the engine.
	receive func(frame string) []string
	// reply returns a frame that the faulty CSMS answers to a frame that
	// the station sent, or an empty text.
	reply func(sent string) string
	// path replaces the station identity in the URL, so that the engine
	// takes a connection that the rule wants refused.
	path func(p *probe) string
	// offer replaces the subprotocol that the station offers.
	offer string
	// door changes how the station connects, so that the engine takes a
	// connection that the rule wants refused, or refuses one that it must
	// take. The number counts the connections of the check from 1.
	door func(p *probe, number int, from door) door
	// open hides from the station that the engine closed the connection.
	open bool
}

// replace is the fault that writes one text in place of another.
func replace(old, changed string) fault {
	return fault{receive: func(frame string) []string {
		return []string{strings.ReplaceAll(frame, old, changed)}
	}}
}

// inject is the fault that makes the station read more frames after each
// CALL of the engine that carries the action.
func inject(action, more string) fault {
	return fault{receive: func(text string) []string {
		if strings.Contains(text, `"`+action+`"`) {
			return []string{text, more}
		}

		return []string{text}
	}}
}

// refuseAnswer turns every answer without the fields of a boot into a
// CALLERROR.
func refuseAnswer(text string) []string {
	if strings.HasPrefix(text, "[3,") && !strings.Contains(text, "interval") {
		id := strings.Split(text, `"`)[1]
		text = `[4,"` + id + `","InternalError","",{}]`
	}

	return []string{text}
}

// probe runs one check. It records a failure instead of reporting it, so the
// same check can run against the engine and against a fault.
type probe struct {
	t       *testing.T
	version string
	fault   fault
	failure string
	// dials counts the connections of the check.
	dials int
	// acted is true once the fault changed the conversation.
	acted atomic.Bool
}

// stopped is the panic that ends a check at its first failure.
type stopped struct{}

// fatalf records why the engine breaks the rule and ends the check.
func (p *probe) fatalf(format string, args ...any) {
	p.failure = fmt.Sprintf(format, args...)

	panic(stopped{})
}

// run runs the check. The field failure then says why it failed, or is empty.
func (p *probe) run(check func(*probe)) {
	defer func() {
		cause := recover()
		if _, ok := cause.(stopped); cause != nil && !ok {
			panic(cause)
		}
	}()

	check(p)
}

// prove runs each rule twice: against the engine, where it must pass, and
// against its fault, where it must fail. It logs how many rules it proved, and
// scripts/strict.sh fails when a rule of a stable file is missing.
func prove(t *testing.T, rules ...rule) {
	t.Helper()
	t.Parallel()

	var proved atomic.Int64

	t.Cleanup(func() {
		t.Logf("strict: %d of %d rules proved", proved.Load(), len(rules))
	})

	for _, one := range rules {
		t.Run(one.version+" "+one.source, func(t *testing.T) {
			t.Parallel()
			quoted(t, one)

			engine := &probe{t: t, version: one.version}
			engine.run(one.check)

			if engine.failure != "" {
				t.Fatalf(
					"the engine breaks %s (%s): %q\n%s",
					one.source, one.version, one.text, engine.failure,
				)
			}

			faulty := &probe{t: t, version: one.version, fault: one.fault}
			faulty.run(one.check)

			if faulty.failure == "" {
				t.Fatalf("the check of %s passes on a CSMS that breaks it",
					one.source)
			}

			if !faulty.acted.Load() {
				t.Fatalf("the check of %s failed before its fault: %s",
					one.source, faulty.failure)
			}

			proved.Add(1)
			t.Logf("fails on a wrong CSMS: %s", faulty.failure)
		})
	}
}

// What the comparison of a quote with the spec leaves out: the signs of
// Markdown, and how the lines are broken.
var (
	markup = regexp.MustCompile(`\n> ?|[*` + "`" + `]`)
	spaces = regexp.MustCompile(`\s+`)
)

// requirement finds the id of a requirement, such as B02.FR.09, in a source.
var requirement = regexp.MustCompile(`(?:[A-Z][0-9]{2}\.)?FR\.[0-9]{2,3}`)

// place returns the part of the spec that the source names: the rows of the
// requirement tables with its id, or the whole spec for a source without one.
func place(spec, source string) string {
	id := requirement.FindString(source)
	if id == "" {
		return spec
	}

	row := regexp.MustCompile(
		`(?m)^\| *` + regexp.QuoteMeta(id) + `\b.*$`,
	)

	return strings.Join(row.FindAllString(spec, -1), "\n")
}

// quoted checks that the text of the rule is in the spec, word for word, and in
// the requirement that the source names.
func quoted(t *testing.T, one rule) {
	t.Helper()

	path := filepath.Join(os.Getenv("STRICT_SPEC"), specFiles[one.version])

	spec, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read the spec: %v", err)
	}

	plain := func(text string) string {
		text = strings.ReplaceAll(text, "<br>", "\n")
		text = markup.ReplaceAllStringFunc(text, func(sign string) string {
			return strings.Trim(sign, "*`> ")
		})

		return strings.TrimSpace(spaces.ReplaceAllString(text, " "))
	}

	if !strings.Contains(
		plain(place(string(spec), one.source)), plain(one.text),
	) {
		t.Fatalf("%s is not in %s: %q", one.source, path, one.text)
	}
}

// decode reads JSON of the engine into a T. It ends the check when the JSON
// has another form.
func decode[T any](p *probe, text json.RawMessage) T {
	var value T

	err := json.Unmarshal(text, &value)
	if err != nil {
		p.fatalf("read %s: %v", text, err)
	}

	return value
}

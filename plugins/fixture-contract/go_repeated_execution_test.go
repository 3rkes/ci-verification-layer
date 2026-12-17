package contract

import (
	"encoding/json"
	"io"
	"strings"
	"testing"
)

// Fixed single-case go test -json excerpt. The package result is separate
// from the last execution of TestWidget.
const repeatedGoRun = `{"Action":"run","Package":"example/widgets","Test":"TestWidget"}
`
const repeatedGoFailure = repeatedGoRun +
	`{"Action":"fail","Package":"example/widgets","Test":"TestWidget"}
`
const repeatedGoEnd = `{"Action":"pass","Package":"example/widgets","Test":"TestWidget"}
{"Action":"fail","Package":"example/widgets"}
`

const repeatedGoJSON = repeatedGoFailure + repeatedGoRun + repeatedGoEnd

func repeatedGoFixture(t *testing.T) (authority, scope) {
	t.Helper()
	v, j := trust(t), job()
	v.Scope.Runner = "go"
	j.Runner = "go"
	v.Catalog = map[string]string{b: "skipped"}
	v.Attempts = []outcome{{key{b, 1}, "failed"}, {key{b, 2}, "passed"}}
	return v, j
}

// Read keys before assigning values so duplicate decoded names and case
// aliases cannot overwrite the identity of a pending execution.
func repeatedGoFields(line string) (map[string]string, bool) {
	d := json.NewDecoder(strings.NewReader(line))
	if tok, err := d.Token(); err != nil || tok != json.Delim('{') {
		return nil, false
	}
	fields := make(map[string]string)
	for d.More() {
		name, err := d.Token()
		if err != nil {
			return nil, false
		}
		key, ok := name.(string)
		if !ok || (key != "Action" && key != "Package" && key != "Test") {
			return nil, false
		}
		if _, seen := fields[key]; seen {
			return nil, false
		}
		tok, err := d.Token()
		value, ok := tok.(string)
		if err != nil || !ok || value == "" {
			return nil, false
		}
		fields[key] = value
	}
	if tok, err := d.Token(); err != nil || tok != json.Delim('}') {
		return nil, false
	}
	_, err := d.Token()
	return fields, err == io.EOF
}

// Interpret only the actions in this synthetic excerpt. Each run opens
// exactly one ordinal and a terminal consumes it.
func repeatedGoTrace(t *testing.T, transcript string) ([]event, int, bool) {
	t.Helper()
	var events []event
	active := false
	exit := -1
	for _, line := range strings.Split(strings.TrimSpace(transcript), "\n") {
		e, valid := repeatedGoFields(line)
		if !valid || exit != -1 || e["Package"] != "example/widgets" {
			return events, exit, false
		}
		if e["Test"] == "" {
			if active {
				return events, exit, false
			}
			switch e["Action"] {
			case "fail":
				exit = 1
			case "pass":
				exit = 0
			default:
				return events, exit, false
			}
			continue
		}
		if e["Test"] != "TestWidget" {
			return events, exit, false
		}
		switch e["Action"] {
		case "run":
			if active {
				return events, exit, false
			}
			active = true
		case "fail", "pass":
			if !active {
				return events, exit, false
			}
			active = false
			r := row(b, len(events)+1, e["Action"]+"ed")
			r.Runner = "go"
			events = append(events, r)
		default:
			return events, exit, false
		}
	}
	return events, exit, exit != -1
}

func TestGoRepeatedExecutionRetainsEarlierFailure(t *testing.T) {
	v, j := repeatedGoFixture(t)
	events, exit, ok := repeatedGoTrace(t, repeatedGoJSON)
	if !ok || exit != 1 || len(events) != 2 || events[0].outcome != v.Attempts[0] || events[1].outcome != v.Attempts[1] {
		t.Fatalf("expected failure then pass and package exit 1, got %v exit=%d valid=%t", events, exit, ok)
	}
	check(t, reconcile(v, j, map[string]string{b: "skipped"}, events), true, key{b, 1})
}

func TestGoRepeatedExecutionRequiresFreshRun(t *testing.T) {
	v, j := repeatedGoFixture(t)
	withoutSecondRun := repeatedGoFailure + repeatedGoEnd
	events, _, ok := repeatedGoTrace(t, withoutSecondRun)
	if ok || len(events) != 1 {
		t.Fatalf("terminal without run: valid=%t events=%v", ok, events)
	}
	check(t, reconcile(v, j, map[string]string{b: "skipped"}, events), false, key{b, 1})
}

func TestGoRepeatedExecutionRejectsStaleAttempt(t *testing.T) {
	v, j := repeatedGoFixture(t)
	events, _, ok := repeatedGoTrace(t, repeatedGoJSON)
	if !ok || len(events) != 2 {
		t.Fatal("invalid repeated execution fixture")
	}
	v.Scope.Attempt = "attempt-2"
	j.Attempt = "attempt-2"
	// Only the passing retry belongs to the current job.
	events[1].Attempt = j.Attempt
	catalog := map[string]string{b: "skipped"}
	check(t, reconcile(v, j, catalog, events), false)
	events[0].Attempt = j.Attempt
	check(t, reconcile(v, j, catalog, events), true, key{b, 1})
}

func TestGoRepeatedExecutionAmbiguousFields(t *testing.T) {
	v, j := repeatedGoFixture(t)
	for _, tc := range []struct{ key, escaped, good, bad string }{
		{"Action", `\u0041ction`, "pass", "fail"},
		{"Package", `\u0050ackage`, "example/widgets", "example/other"},
		{"Test", `\u0054est`, "TestWidget", "TestOther"},
	} {
		original := `"` + tc.key + `":"` + tc.good + `"`
		for _, name := range []string{tc.key, strings.ToLower(tc.key), tc.escaped} {
			conflict := `"` + name + `":"` + tc.bad + `"`
			for _, pair := range []string{original + "," + conflict, conflict + "," + original} {
				t.Run(pair, func(t *testing.T) {
					transcript := repeatedGoFailure + repeatedGoRun + strings.Replace(repeatedGoEnd, original, pair, 1)
					events, exit, ok := repeatedGoTrace(t, transcript)
					if ok || exit != -1 || len(events) != 1 || events[0].outcome != v.Attempts[0] {
						t.Fatalf("expected only the confirmed failure, got %v exit=%d valid=%t", events, exit, ok)
					}
					check(t, reconcile(v, j, map[string]string{b: "skipped"}, events), false, key{b, 1})
				})
			}
		}
	}
}

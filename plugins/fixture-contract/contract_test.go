package contract

import (
	"encoding/json"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode"
	"unicode/utf8"
)

type scope struct {
	Repo      string `json:"repo"`
	Head      string `json:"head_sha"`
	Runner    string `json:"runner"`
	Inventory string `json:"inventory_id"`
	Decision  string `json:"decision_id"`
	PR        int    `json:"pr"`
	Run       string `json:"run_id"`
	Attempt   string `json:"run_attempt_id"`
}

type key struct {
	ID string `json:"test_id"`
	N  int    `json:"test_attempt"`
}

type outcome struct {
	key
	Result string `json:"result"`
}

type authority struct {
	EventVersion string `json:"event_version"`
	Scope        scope
	Catalog      map[string]string
	Terminal     bool
	Attempts     []outcome
}

// Event fields follow test-events.v1. Coordinator metadata stays outside the row.
// A pointer distinguishes an omitted coverage field from a measured empty array.
type event struct {
	outcome
	Version  string    `json:"version"`
	Repo     string    `json:"repo"`
	Head     string    `json:"head_sha"`
	Runner   string    `json:"runner"`
	Run      string    `json:"run_id"`
	Attempt  string    `json:"run_attempt_id"`
	Time     string    `json:"observed_at"`
	Duration int       `json:"duration_ms"`
	Coverage *[]string `json:"coverage,omitempty"`
}

const (
	a = "civ_11111111111111111111111111111111"
	b = "civ_22222222222222222222222222222222"
)

func trust(t *testing.T) authority {
	t.Helper()
	data, err := os.ReadFile("trust.json")
	if err != nil {
		t.Fatal(err)
	}
	var v authority
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// These synthetic job and reporter inputs are supplied independently of trust.json.
func job() scope {
	return scope{"example/widgets", "1111111111111111111111111111111111111111",
		"pytest", "inventory-7", "decision-7", 17, "run-11", "attempt-1"}
}

func collected() map[string]string {
	return map[string]string{a: "selected", b: "skipped"}
}

func row(id string, n int, result string) event {
	j := job()
	return event{
		outcome: outcome{key{id, n}, result}, Version: "test-events.v1",
		Repo: j.Repo, Head: j.Head, Runner: j.Runner, Run: j.Run, Attempt: j.Attempt,
		Time: "2026-01-01T00:00:00Z", Duration: 1,
	}
}

func rows() []event {
	return []event{row(a, 1, "passed"), row(b, 1, "passed"), row(b, 2, "failed")}
}

type comparison struct {
	// The caller supplies one immutable scope per comparison.
	confirmed map[key]event
	total     *int
}

var (
	utcPattern   = regexp.MustCompile(`^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(\.\d+)?Z$`)
	aliasPattern = regexp.MustCompile(`^civ_[0-9a-f]{32}$`)
	headPattern  = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)
)

func validScopeIdentifier(value string) bool {
	if !utf8.ValidString(value) || utf8.RuneCountInString(value) > 1024 {
		return false
	}
	nonblank := false
	for _, r := range value {
		if r < 0x20 || r == 0x7f {
			return false
		}
		if !unicode.IsSpace(r) {
			nonblank = true
		}
	}
	return nonblank
}

func validBinding(v authority) bool {
	s := v.Scope
	switch s.Runner {
	case "pytest", "go", "jest", "vitest":
	default:
		return false
	}
	if v.EventVersion != "test-events.v1" || s.PR < 1 ||
		!validScopeIdentifier(s.Repo) || !headPattern.MatchString(s.Head) || s.Inventory == "" ||
		s.Decision == "" || !validScopeIdentifier(s.Run) || !validScopeIdentifier(s.Attempt) || len(v.Catalog) == 0 {
		return false
	}
	for id, partition := range v.Catalog {
		if !aliasPattern.MatchString(id) || (partition != "selected" && partition != "skipped") {
			return false
		}
	}
	return true
}

// Only unambiguous, registered outcomes can corroborate individual rows.
// A bad or missing entry also prevents the ledger from certifying a total.
func ledger(v authority) (map[key]string, bool) {
	expected := make(map[key]string)
	seen := make(map[key]bool)
	count := make(map[string]int)
	last := make(map[string]int)
	valid := true
	for _, x := range v.Attempts {
		if _, registered := v.Catalog[x.ID]; !registered || x.N < 1 {
			valid = false
			continue
		}
		if seen[x.key] {
			// Even a third copy must not revive an ambiguous key.
			delete(expected, x.key)
			valid = false
			continue
		}
		seen[x.key] = true
		count[x.ID]++
		last[x.ID] = max(last[x.ID], x.N)
		switch x.Result {
		case "passed", "failed", "skipped", "error":
			expected[x.key] = x.Result
		default:
			valid = false
		}
	}
	for id := range v.Catalog {
		// Distinct positive integers cover 1..last exactly iff count == last.
		if count[id] == 0 || count[id] != last[id] {
			valid = false
		}
	}
	return expected, valid
}

func reconcile(v authority, j scope, catalog map[string]string, events []event) comparison {
	c := comparison{confirmed: make(map[key]event)}
	if !validBinding(v) || j != v.Scope || !maps.Equal(catalog, v.Catalog) {
		return c
	}

	expected, valid := ledger(v)
	complete := valid && v.Terminal
	seen := make(map[key]string)
	matched := make(map[key]bool)
	for _, e := range events {
		if e.Version != v.EventVersion || e.Repo != j.Repo ||
			e.Head != j.Head || e.Runner != j.Runner ||
			e.Run != j.Run || e.Attempt != j.Attempt {
			complete = false
			continue
		}
		// Canonical encoding compares the whole synthetic event on redelivery.
		payload, err := json.Marshal(e)
		if err != nil {
			panic(err)
		}
		if prior, ok := seen[e.key]; ok && prior != string(payload) {
			complete = false
		} else {
			seen[e.key] = string(payload)
		}
		result, ok := expected[e.key]
		if !ok || result != e.Result {
			complete = false
			continue
		}
		// Bad timing prevents certification but cannot erase a corroborated failure.
		if _, err := time.Parse(time.RFC3339, e.Time); err != nil || e.Duration < 0 || !utcPattern.MatchString(e.Time) {
			complete = false
		}
		matched[e.key] = true
		if catalog[e.ID] == "skipped" && (result == "failed" || result == "error") {
			if _, already := c.confirmed[e.key]; !already {
				c.confirmed[e.key] = e
			}
		}
	}
	if complete && len(matched) == len(expected) {
		n := len(c.confirmed)
		c.total = &n
	}
	return c
}

func check(t *testing.T, c comparison, complete bool, misses ...key) {
	t.Helper()
	if (c.total != nil) != complete || (complete && *c.total != len(misses)) {
		t.Fatalf("unexpected total %v, expected complete=%t and count=%d", c.total, complete, len(misses))
	}
	if len(c.confirmed) != len(misses) {
		t.Fatalf("confirmed %v, expected %v", c.confirmed, misses)
	}
	for _, k := range misses {
		if _, ok := c.confirmed[k]; !ok {
			t.Fatalf("missing occurrence %v", k)
		}
	}
}

func TestAttempts(t *testing.T) {
	v, j, catalog := trust(t), job(), collected()
	r := rows()
	k := key{b, 2}
	run := func(events []event) comparison { return reconcile(v, j, catalog, events) }

	check(t, run(r), true, k)
	check(t, run(r[:2]), false) // Both cases passed once, but retry 2 is absent.
	check(t, run(r[1:]), false, k)
	check(t, run(append(slices.Clone(r), r[2])), true, k)

	for _, conflicting := range []event{row(b, 1, "failed"), row(b, 2, "passed")} {
		check(t, run(append(slices.Clone(r), conflicting)), false, k)
		check(t, run(append([]event{conflicting}, r...)), false, k)
	}
	changed := r[2]
	changed.Duration++
	c := run(append(slices.Clone(r), changed))
	check(t, c, false, k)
	if c.confirmed[k].Duration != r[2].Duration {
		t.Fatal("conflicting delivery replaced the original occurrence")
	}
	check(t, run(append(slices.Clone(r), row(b, 3, "failed"))), false, k)

	v.Terminal = false
	check(t, run(r), false, k)
	v.Terminal = true
	v.Attempts = append(v.Attempts, outcome{key{b, 3}, "error"})
	check(t, run(append(slices.Clone(r), row(b, 3, "error"))), true, k, key{b, 3})
	v.Attempts = v.Attempts[:2]
	check(t, run(r[:2]), true) // Independently complete run with zero misses.
}

func TestScope(t *testing.T) {
	v, r := trust(t), rows()
	for _, change := range []func(*scope){
		func(j *scope) { j.Repo += "-old" },
		func(j *scope) { j.Head = "2222222222222222222222222222222222222222" },
		func(j *scope) { j.Runner = "go" },
		func(j *scope) { j.Inventory += "-old" },
		func(j *scope) { j.Decision += "-old" },
		func(j *scope) { j.PR++ },
		func(j *scope) { j.Run += "-old" },
		func(j *scope) { j.Attempt = "attempt-2" },
	} {
		j := job()
		change(&j)
		check(t, reconcile(v, j, collected(), r), false)
	}

	catalog := collected()
	delete(catalog, b)
	catalog["civ_33333333333333333333333333333333"] = "skipped"
	check(t, reconcile(v, job(), catalog, r), false)

	for _, change := range []func(*event){
		func(e *event) { e.Repo += "-old" },
		func(e *event) { e.Head = "2222222222222222222222222222222222222222" },
		func(e *event) { e.Runner = "jest" },
		func(e *event) { e.Run += "-old" },
		func(e *event) { e.Attempt = "attempt-2" },
		func(e *event) { e.ID = "civ_33333333333333333333333333333333" },
	} {
		stale := slices.Clone(r)
		change(&stale[2])
		check(t, reconcile(v, job(), collected(), stale), false)
	}
}

func TestCoverageWire(t *testing.T) {
	empty := []string{}
	for _, coverage := range []*[]string{nil, &empty} {
		e := row(a, 1, "passed")
		e.Coverage = coverage
		payload, err := json.Marshal(e)
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(payload, &fields); err != nil {
			t.Fatal(err)
		}
		value, present := fields["coverage"]
		if present != (coverage != nil) || (present && string(value) != "[]") {
			t.Fatalf("coverage encoded as %q, present=%t", value, present)
		}
	}
}

func TestNativeParityExpectations(t *testing.T) {
	type trace struct {
		exit     int
		attempts []outcome
	}
	equal := func(x, y trace) bool {
		return x.exit == y.exit && slices.Equal(x.attempts, y.attempts)
	}
	failure := outcome{key{b, 1}, "failed"}
	retry := outcome{key{b, 2}, "passed"}
	for _, native := range []trace{{1, []outcome{failure}}, {0, []outcome{failure, retry}}} {
		withReporter := trace{native.exit, slices.Clone(native.attempts)}
		if !equal(native, withReporter) {
			t.Fatal("unchanged native trace rejected")
		}
		withReporter.exit ^= 1
		if equal(native, withReporter) {
			t.Fatal("changed status accepted")
		}
		if equal(native, trace{native.exit, native.attempts[1:]}) {
			t.Fatal("lost native attempt accepted")
		}
	}
}

func TestMissingFailedRetryByRunner(t *testing.T) {
	for _, runner := range []string{"pytest", "go", "jest", "vitest"} {
		t.Run(runner, func(t *testing.T) {
			v, j, r := trust(t), job(), rows()
			// Instantiate the same synthetic scenario for each runner.
			// Neither the ledger nor the catalog is built from r.
			v.Scope.Runner = runner
			j.Runner = runner
			for i := range r {
				r[i].Runner = runner
			}
			check(t, reconcile(v, j, collected(), r), true, key{b, 2})
			check(t, reconcile(v, j, collected(), r[:2]), false)

			foreign := "pytest"
			if runner == foreign {
				foreign = "go"
			}
			r[2].Runner = foreign
			check(t, reconcile(v, j, collected(), r), false)
		})
	}
}

func TestMalformedLedger(t *testing.T) {
	k := key{b, 2}
	cases := []struct {
		name   string
		edit   func(*authority)
		misses []key
	}{
		{"wrong version", func(v *authority) { v.EventVersion = "test-events.v2" }, nil},
		{"empty catalog", func(v *authority) { clear(v.Catalog) }, nil},
		{"unregistered attempt", func(v *authority) { delete(v.Catalog, b) }, nil},
		{"invalid alias", func(v *authority) { v.Catalog["civ_short"] = "selected" }, nil},
		{"invalid partition", func(v *authority) { v.Catalog[a] = "unknown" }, nil},
		{"empty ledger", func(v *authority) { v.Attempts = nil }, nil},
		{"catalog case absent", func(v *authority) { v.Attempts = v.Attempts[1:] }, []key{k}},
		{"missing first ordinal", func(v *authority) {
			v.Attempts = slices.Delete(v.Attempts, 1, 2)
		}, []key{k}},
		{"interior gap", func(v *authority) {
			v.Attempts = append(v.Attempts, outcome{key{b, 4}, "passed"})
		}, []key{k}},
		{"zero ordinal", func(v *authority) { v.Attempts[0].N = 0 }, []key{k}},
		{"invalid result", func(v *authority) { v.Attempts[2].Result = "unknown" }, nil},
		{"duplicate ordinal", func(v *authority) {
			v.Attempts = append(v.Attempts, v.Attempts[0])
		}, []key{k}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v := trust(t)
			tc.edit(&v)
			// Let the supplied catalog agree even when the ledger is malformed.
			// This exercises ledger validation independently of snapshot mismatch.
			check(t, reconcile(v, job(), maps.Clone(v.Catalog), rows()), false, tc.misses...)
		})
	}
}

func TestConflictingLedgerCannotCertifyZero(t *testing.T) {
	// Exercise both orders and a third delivery of the original value.
	// A last-write-wins ledger could otherwise certify all passing rows.
	for _, results := range [][]string{
		{"failed", "passed"}, {"passed", "failed"}, {"failed", "passed", "failed"},
	} {
		v := trust(t)
		v.Attempts = v.Attempts[:2]
		for _, result := range results {
			v.Attempts = append(v.Attempts, outcome{key{b, 2}, result})
		}
		for _, observed := range []string{"passed", "failed"} {
			r := rows()
			r[2].Result = observed
			check(t, reconcile(v, job(), collected(), r), false)
		}
		// The ambiguity is local to b/2. A distinct, attested b/3 survives.
		v.Attempts = append(v.Attempts, outcome{key{b, 3}, "error"})
		r := append(rows(), row(b, 3, "error"))
		check(t, reconcile(v, job(), collected(), r), false, key{b, 3})
	}
}

func TestRejectedEventCannotCompleteLedger(t *testing.T) {
	for _, change := range []func(*event){
		func(e *event) { e.Version = "" },
		func(e *event) { e.Version = "test-events.v2" },
		func(e *event) { e.Result = "unknown" },
	} {
		r := rows()
		change(&r[2])
		check(t, reconcile(trust(t), job(), collected(), r), false)
	}
}

func TestRunnerTimingRequiredForCompleteTotal(t *testing.T) {
	for _, runner := range []string{"pytest", "jest", "vitest", "go"} {
		t.Run(runner, func(t *testing.T) {
			v, j := trust(t), job()
			v.Scope.Runner, j.Runner = runner, runner
			fresh := func() []event {
				r := rows()
				for i := range r {
					r[i].Runner = runner
				}
				return r
			}
			for name, change := range map[string]func(*event){
				"negative":   func(e *event) { e.Duration = -1 },
				"blank":      func(e *event) { e.Time = "" },
				"impossible": func(e *event) { e.Time = "2026-02-29T00:00:00Z" },
				"offset":     func(e *event) { e.Time = "2026-01-01T00:00:00+00:00" },
			} {
				for label, i := range map[string]int{"pass": 0, "failed_retry": 2} {
					t.Run(name+"/"+label, func(t *testing.T) {
						r := fresh()
						valid := r[i]
						change(&r[i])
						check(t, reconcile(v, j, collected(), r), false, key{b, 2})
						check(t, reconcile(v, j, collected(), append(r, valid)), false, key{b, 2})
						check(t, reconcile(v, j, collected(), append([]event{valid}, r...)), false, key{b, 2})
					})
				}
			}
			r := fresh()
			r[2].Duration = 0
			r[2].Time = "2024-02-29T12:34:56.123Z"
			check(t, reconcile(v, j, collected(), r), true, key{b, 2})
		})
	}
}

func TestRunnerScopeStringBounds(t *testing.T) {
	for _, runner := range []string{"pytest", "jest", "vitest", "go"} {
		for _, field := range []string{"Repo", "Run", "Attempt"} {
			for _, tc := range []struct {
				name, value string
				valid       bool
			}{
				{"empty", "", false},
				{"whitespace", " \u2003 ", false},
				{"invalid_utf8", "x\xff", false},
				{"nul", "x\x00y", false},
				{"tab", "x\ty", false},
				{"control", "x\x1fy", false},
				{"del", "x\x7fy", false},
				{"too_long", strings.Repeat("界", 1025), false},
				{"maximum", strings.Repeat("界", 1024), true},
				{"minimum", "界", true},
				{"padded", " x ", true},
			} {
				t.Run(runner+"/"+field+"/"+tc.name, func(t *testing.T) {
					v, j, r := trust(t), job(), rows()
					v.Scope.Runner, j.Runner = runner, runner
					switch field {
					case "Repo":
						v.Scope.Repo, j.Repo = tc.value, tc.value
					case "Run":
						v.Scope.Run, j.Run = tc.value, tc.value
					case "Attempt":
						v.Scope.Attempt, j.Attempt = tc.value, tc.value
					}
					for i := range r {
						r[i].Runner = runner
						r[i].Repo, r[i].Run, r[i].Attempt = j.Repo, j.Run, j.Attempt
					}
					c := reconcile(v, j, collected(), r)
					if tc.valid {
						check(t, c, true, key{b, 2})
					} else {
						check(t, c, false)
					}
				})
			}
		}
	}
}

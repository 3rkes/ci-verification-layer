package nightobserver

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/3rkes/ci-verification-layer/api/adapter"
)

// Literal assignments from the synthetic catalog in docs/event-id-safety.md.
const (
	selectedAlias = "civ_11111111111111111111111111111111"
	omittedAlias  = "civ_22222222222222222222222222222222"
)

type run struct {
	workflow  string
	scheduled bool
	start     time.Time
	a         adapter.Attempt
	results   adapter.Results
}
type fake struct {
	terminals []Terminal
	t         *testing.T
	target    adapter.Target
	inv       adapter.Inventory
	runs      []run
	err       error
}

func (f *fake) ObserveFullRun(_ context.Context, target adapter.Target) (adapter.Observation, error) {
	f.t.Helper()
	if target != f.target {
		f.t.Fatal("observation target changed", target)
	}
	var obs adapter.Observation
	for _, v := range f.runs {
		if v.scheduled && v.workflow == target.WorkflowID && !v.start.Before(target.Start) && v.start.Before(target.End) && v.a.Repo == target.Repo && v.a.HeadSHA == target.HeadSHA && v.a.Runner == target.Runner {
			obs.Attempts = append(obs.Attempts, v.a)
		}
	}
	return obs, f.err
}
func (f *fake) ReadRunResults(_ context.Context, a adapter.Attempt, inv adapter.Inventory) (adapter.Results, error) {
	f.t.Helper()
	if !reflect.DeepEqual(inv, f.inv) {
		f.t.Fatal("inventory changed", inv)
	}
	for _, v := range f.runs {
		if v.a == a {
			return v.results, nil
		}
	}
	f.t.Fatal("unknown attempt", a)
	return adapter.Results{}, nil
}
func fixture(t *testing.T) (*Observer, *fake, run) {
	t.Helper()
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	target := adapter.Target{Repo: "org/repo", HeadSHA: strings.Repeat("b", 40), Runner: "go", WorkflowID: "night.yml", Start: start, End: start.Add(time.Hour)}
	d := adapter.Decision{Change: adapter.Change{Repo: target.Repo, HeadSHA: target.HeadSHA, BaseSHA: strings.Repeat("a", 40), PR: "8"}, DecisionID: "d", InventoryID: "i", Runner: "go"}
	inv := adapter.Inventory{Decision: d, TestIDs: []string{omittedAlias, selectedAlias}}
	o, err := New(target, inv, []string{selectedAlias})
	if err != nil {
		t.Fatal(err)
	}
	a := adapter.Attempt{Repo: target.Repo, HeadSHA: target.HeadSHA, Runner: "go", RunID: "run", RunAttemptID: "one"}
	v := run{target.WorkflowID, true, start, a, adapter.Results{Attempt: a, DeliveryComplete: true, Complete: true}}
	return o, &fake{t: t, target: target, inv: inv}, v
}
func row(a adapter.Attempt, id string, n int, outcome string) json.RawMessage {
	b, err := json.Marshal(map[string]any{"version": "test-events.v1", "repo": a.Repo, "head_sha": a.HeadSHA, "runner": a.Runner, "run_id": a.RunID, "run_attempt_id": a.RunAttemptID, "test_id": id, "test_attempt": n, "result": outcome, "observed_at": "2026-12-01T00:10:00Z", "duration_ms": 10})
	if err != nil {
		panic(err)
	}
	return b
}
func check(t *testing.T, o *Observer, f *fake, candidates, misses int, final bool) Receipt {
	t.Helper()
	r, err := o.Poll(context.Background(), f, f.terminals...)
	if !errors.Is(err, f.err) || len(r.Candidates) != candidates || len(r.ObservedMisses) != misses || (r.FinalMisses != nil) != final || final && *r.FinalMisses != misses {
		t.Fatalf("receipt %+v, error %v", r, err)
	}
	return r
}
func (f *fake) fixed(a adapter.Attempt, occurrences ...Occurrence) Terminal {
	return Terminal{f.target, f.inv.Decision, a, occurrences}
}
func TestWindowAndLateAmbiguity(t *testing.T) {
	o, f, v := fixture(t)
	for i := 0; i < 7; i++ {
		other := v
		switch i {
		case 0:
			other.workflow = "Night.yml"
		case 1:
			other.start = f.target.End
		case 2:
			other.start = v.start.Add(-time.Nanosecond)
		case 3:
			other.a.HeadSHA = "else"
		case 4:
			other.a.Repo = "other"
		case 5:
			other.a.Runner = "pytest"
		case 6:
			other.scheduled = false
		}
		f.runs = append(f.runs, other)
	}
	check(t, o, f, 0, 0, false)
	v.results.Events = []json.RawMessage{row(v.a, omittedAlias, 1, "failed"), row(v.a, omittedAlias, 2, "error"), row(v.a, omittedAlias, 3, "passed"), row(v.a, selectedAlias, 1, "failed")}
	f.terminals = []Terminal{f.fixed(v.a, Occurrence{omittedAlias, 1}, Occurrence{omittedAlias, 2}, Occurrence{omittedAlias, 3}, Occurrence{selectedAlias, 1})}
	f.runs = []run{v, v}
	receipt := check(t, o, f, 1, 2, true)
	if receipt.ObservedMisses[0] != (Miss{v.a, omittedAlias, 1}) || receipt.ObservedMisses[1] != (Miss{v.a, omittedAlias, 2}) {
		t.Fatal(receipt)
	}
	f.runs = nil
	check(t, o, f, 1, 2, false)
	late := v
	late.start = f.target.End.Add(-time.Nanosecond)
	late.a.RunAttemptID = "two"
	late.results.Attempt = late.a
	late.results.Events = []json.RawMessage{row(late.a, omittedAlias, 1, "error"), row(late.a, selectedAlias, 1, "passed")}
	f.runs = []run{v, late}
	check(t, o, f, 2, 3, false)
	f.runs = []run{v}
	check(t, o, f, 2, 3, false)
}
func TestPartiallyWrongScope(t *testing.T) {
	for _, field := range []string{"repo", "head_sha", "runner", "run_id", "run_attempt_id", "test_id"} {
		t.Run(field, func(t *testing.T) {
			o, f, v := fixture(t)
			f.terminals = []Terminal{f.fixed(v.a, Occurrence{selectedAlias, 1}, Occurrence{omittedAlias, 1})}
			var foreign map[string]any
			if err := json.Unmarshal(row(v.a, omittedAlias, 2, "failed"), &foreign); err != nil {
				t.Fatal(err)
			}
			foreign[field] = "other"
			bad, err := json.Marshal(foreign)
			if err != nil {
				t.Fatal(err)
			}
			v.results.Events = []json.RawMessage{bad, row(v.a, omittedAlias, 1, "error"), row(v.a, selectedAlias, 1, "passed")}
			f.runs = []run{v}
			check(t, o, f, 1, 1, false)
			v.results.Attempt.RunAttemptID = "foreign"
			f.runs = []run{v}
			check(t, o, f, 1, 1, false)
		})
	}
}
func TestIncompleteRetriesAndZero(t *testing.T) {
	o, f, v := fixture(t)
	v.results.Events = []json.RawMessage{row(v.a, selectedAlias, 1, "failed"), row(v.a, omittedAlias, 1, "skipped")}
	f.runs = []run{v}
	check(t, o, f, 1, 0, false)
	f.terminals = []Terminal{f.fixed(v.a, Occurrence{selectedAlias, 1}, Occurrence{omittedAlias, 1}, Occurrence{omittedAlias, 2})}
	v.results.Events = append(v.results.Events, row(v.a, omittedAlias, 2, "passed"))
	f.runs = []run{v}
	check(t, o, f, 1, 0, true)
	f.err = errors.New("partial observation")
	check(t, o, f, 1, 0, false)
	f.err = nil
	v.results.DeliveryComplete = false
	f.runs = []run{v}
	check(t, o, f, 1, 0, false)
	v.results.DeliveryComplete = true
	v.results.Events = append(v.results.Events, row(v.a, omittedAlias, 2, "failed"))
	f.runs = []run{v}
	check(t, o, f, 1, 1, false)
}

func TestFixedAttemptAndWindowComposition(t *testing.T) {
	o, f, a := fixture(t)
	terminal := f.fixed(a.a, Occurrence{omittedAlias, 1}, Occurrence{omittedAlias, 2}, Occurrence{selectedAlias, 1})
	f.terminals = []Terminal{terminal}
	// Both tests pass, but independent completion lists an earlier omitted attempt.
	a.results.Events = []json.RawMessage{row(a.a, omittedAlias, 2, "passed"), row(a.a, selectedAlias, 1, "passed")}
	f.runs = []run{a}
	check(t, o, f, 1, 0, false)
	failure := row(a.a, omittedAlias, 1, "failed")
	a.results.Events = append(a.results.Events, failure, failure)
	f.runs = []run{a}
	f.terminals = nil
	check(t, o, f, 1, 1, false)
	wrong := terminal
	wrong.Target.Start = wrong.Target.Start.Add(time.Minute)
	f.terminals = []Terminal{wrong}
	check(t, o, f, 1, 1, false)
	wrong = terminal
	wrong.Attempt.RunAttemptID = "other"
	f.terminals = []Terminal{wrong}
	check(t, o, f, 1, 1, false)
	wrong = terminal
	wrong.Decision.InventoryID = "other"
	f.terminals = []Terminal{wrong}
	check(t, o, f, 1, 1, false)
	wrong = terminal
	wrong.Occurrences = wrong.Occurrences[:2]
	f.terminals = []Terminal{wrong, terminal}
	check(t, o, f, 1, 1, false)
	f.terminals = []Terminal{terminal}
	expected := Miss{a.a, omittedAlias, 1}
	if r := check(t, o, f, 1, 1, true); r.ObservedMisses[0] != expected {
		t.Fatal(r)
	}
	foreign := a
	foreign.a.HeadSHA = strings.Repeat("c", 40)
	f.runs = []run{foreign, a}
	check(t, o, f, 1, 1, true)
	b := a
	b.a.RunAttemptID = "two"
	b.results = adapter.Results{Attempt: b.a}
	f.runs = []run{a, b}
	if r := check(t, o, f, 2, 1, false); r.ObservedMisses[0] != expected {
		t.Fatal(r)
	}
}

func TestUnregisteredAliasPreservesConfirmedMiss(t *testing.T) {
	o, f, v := fixture(t)
	f.terminals = []Terminal{f.fixed(v.a, Occurrence{selectedAlias, 1}, Occurrence{omittedAlias, 1})}
	v.results.Events = []json.RawMessage{row(v.a, selectedAlias, 1, "passed"), row(v.a, omittedAlias, 1, "failed")}
	f.runs = []run{v}
	confirmed := Miss{v.a, omittedAlias, 1}
	if r := check(t, o, f, 1, 1, true); r.ObservedMisses[0] != confirmed {
		t.Fatal(r)
	}

	// Correct run and valid alias spelling, but absent from the trusted inventory.
	const unregisteredAlias = "civ_33333333333333333333333333333333"
	v.results.Events = append(v.results.Events, row(v.a, unregisteredAlias, 1, "failed"))
	f.runs = []run{v}
	if r := check(t, o, f, 1, 1, false); r.ObservedMisses[0] != confirmed {
		t.Fatal(r)
	}
}

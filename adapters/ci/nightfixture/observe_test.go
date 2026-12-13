package nightfixture

import (
	"reflect"
	"strings"
	"testing"
)

func fixture() (Target, Candidate) {
	b := Binding{"fixture/project", "nightly", "rev-a", "go"}
	target := Target{b, "2026-12-13T00:00:00Z", "2026-12-14T00:00:00Z"}
	row := Candidate{b, "run-a", "1", "schedule", target.StartUTC, "failure"}
	return target, row
}

func check(t *testing.T, target Target, snapshot Snapshot, state State, want ...Candidate) {
	t.Helper()
	got := Observe(target, snapshot)
	if got.State != state || len(got.Attempts) != len(want) {
		t.Fatalf("got %#v, want %s with %d attempts", got, state, len(want))
	}
	if state == Empty && got.Attempts == nil {
		t.Fatal("verified empty snapshot must return an explicit empty slice")
	}
	for i := range want {
		if got.Attempts[i] != want[i] {
			t.Fatalf("attempt %d: got %#v, want %#v", i, got.Attempts[i], want[i])
		}
	}
}

func TestExactBindingAndWindow(t *testing.T) {
	target, row := fixture()
	for name, edit := range map[string]func(*Candidate){
		"repo":     func(r *Candidate) { r.Repo = "Fixture/project" },
		"workflow": func(r *Candidate) { r.WorkflowID = "Nightly" },
		"revision": func(r *Candidate) { r.Revision = "rev-ab" },
		"runner":   func(r *Candidate) { r.Runner = "Go" },
		"event":    func(r *Candidate) { r.Event = "workflow_dispatch" },
		"early":    func(r *Candidate) { r.StartedUTC = "2026-12-12T23:59:59Z" },
		"end":      func(r *Candidate) { r.StartedUTC = target.EndUTC },
	} {
		t.Run(name, func(t *testing.T) {
			other := row
			edit(&other)
			check(t, target, Snapshot{true, []Candidate{other}}, Empty)
		})
	}
	check(t, target, Snapshot{true, []Candidate{row}}, Unique, row)
	row.StartedUTC = "2026-12-13T23:59:59Z"
	check(t, target, Snapshot{true, []Candidate{row}}, Unique, row)
}

func TestRedeliveryAndLateAttempts(t *testing.T) {
	target, first := fixture()
	check(t, target, Snapshot{true, []Candidate{first, first}}, Unique, first)

	retry := first
	retry.AttemptID, retry.Outcome = "2", "success"
	second := first
	second.RunID = "run-b"
	rows := []Candidate{second, retry, first, retry}
	original := append([]Candidate(nil), rows...)
	for i := 0; i < 2; i++ {
		check(t, target, Snapshot{true, rows}, Ambiguous, first, retry, second)
	}
	if !reflect.DeepEqual(rows, original) {
		t.Fatal("observation modified the producer snapshot")
	}
}

func TestConflictingRedelivery(t *testing.T) {
	target, first := fixture()
	independent := first
	independent.RunID = "run-b"
	for _, edit := range []func(*Candidate){
		func(r *Candidate) { r.Outcome = "success" },
		func(r *Candidate) { r.Revision = "rev-b" },
		func(r *Candidate) { r.StartedUTC = target.EndUTC },
	} {
		changed := first
		edit(&changed)
		check(t, target, Snapshot{true, []Candidate{first, changed, independent}},
			Conflict, independent)
		check(t, target, Snapshot{true, []Candidate{changed, independent, first}},
			Conflict, independent)
	}
	otherRepo := first
	otherRepo.Repo = "another/project"
	check(t, target, Snapshot{true, []Candidate{first, otherRepo}}, Unique, first)
}

func TestEmptyAndPartialEvidence(t *testing.T) {
	target, row := fixture()
	check(t, target, Snapshot{true, []Candidate{}}, Empty)
	check(t, target, Snapshot{true, nil}, Insufficient)
	check(t, target, Snapshot{false, []Candidate{}}, Insufficient)
	check(t, target, Snapshot{false, []Candidate{row}}, Insufficient, row)
	for _, edit := range []func(*Candidate){
		func(r *Candidate) { r.Repo = "" },
		func(r *Candidate) { r.WorkflowID = "" },
		func(r *Candidate) { r.Revision = "" },
		func(r *Candidate) { r.Runner = "" },
		func(r *Candidate) { r.RunID = "" },
		func(r *Candidate) { r.AttemptID = "" },
		func(r *Candidate) { r.Event = "" },
		func(r *Candidate) { r.StartedUTC = "" },
	} {
		partial := row
		edit(&partial)
		check(t, target, Snapshot{true, []Candidate{partial, row}}, Insufficient, row)
	}
}

func TestInvalidInputAndBounds(t *testing.T) {
	target, row := fixture()
	for _, edit := range []func(*Target){
		func(v *Target) { v.WorkflowID = "" },
		func(v *Target) { v.Repo = "fixture project" },
		func(v *Target) { v.Revision = "" },
		func(v *Target) { v.Runner = "" },
		func(v *Target) { v.StartUTC = v.EndUTC },
		func(v *Target) { v.StartUTC, v.EndUTC = v.EndUTC, v.StartUTC },
		func(v *Target) { v.EndUTC = "2026-12-14T00:00:00+00:00" },
	} {
		bad := target
		edit(&bad)
		check(t, bad, Snapshot{true, []Candidate{}}, Invalid)
	}
	for _, edit := range []func(*Candidate){
		func(r *Candidate) { r.StartedUTC = "2026-02-30T00:00:00Z" },
		func(r *Candidate) { r.StartedUTC = "2026-12-13T00:00:00.1Z" },
		func(r *Candidate) { r.RunID = strings.Repeat("x", 257) },
		func(r *Candidate) { r.Outcome = "unsafe\nvalue" },
	} {
		bad := row
		edit(&bad)
		check(t, target, Snapshot{true, []Candidate{bad}}, Invalid)
	}
	row.RunID = strings.Repeat("x", 256)
	rows := make([]Candidate, maxRows)
	for i := range rows {
		rows[i] = row
	}
	check(t, target, Snapshot{true, rows}, Unique, row)
	check(t, target, Snapshot{true, append(rows, row)}, Invalid)
}

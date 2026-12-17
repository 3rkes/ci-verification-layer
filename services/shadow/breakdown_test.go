package shadow

import (
	"reflect"
	"slices"
	"testing"
)

func TestBreakDownMissesFromComparison(t *testing.T) {
	misses, err := ComputeMisses([]string{"selected"}, []TestResult{
		{TestID: "A", Outcome: Failed, Flaky: true},
		{TestID: "selected", Outcome: Failed},
		{TestID: "B", Outcome: Failed},
		{TestID: "A", Outcome: Failed},
		{TestID: "A", Outcome: Passed},
	})
	if err != nil {
		t.Fatal(err)
	}
	original := slices.Clone(misses)
	got := BreakDownMisses(misses)
	want := &MissBreakdown{
		Total: 3,
		Rows:  []Miss{{TestID: "A", Flaky: true}, {TestID: "B"}, {TestID: "A"}},
		ByID:  []MissCount{{TestID: "A", Count: 2}, {TestID: "B", Count: 1}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if !slices.Equal(misses, original) {
		t.Fatal("breakdown mutated input")
	}
	got.Rows[0].Flaky = false
	if !slices.Equal(misses, original) {
		t.Fatal("rows alias input")
	}
}

func TestBreakDownMissesEvidence(t *testing.T) {
	if got := BreakDownMisses(nil); got != nil {
		t.Fatalf("missing evidence yielded %+v", got)
	}
	want := &MissBreakdown{Rows: []Miss{}, ByID: []MissCount{}}
	if got := BreakDownMisses([]Miss{}); !reflect.DeepEqual(got, want) {
		t.Fatalf("empty evidence yielded %+v", got)
	}
}

func TestBreakDownMissesOpaqueIDs(t *testing.T) {
	rows := []Miss{{TestID: "z"}, {TestID: "Z"}, {TestID: " z"}, {TestID: "z"}, {TestID: "z "}}
	want := []MissCount{{"z", 2}, {"Z", 1}, {" z", 1}, {"z ", 1}}
	got := BreakDownMisses(rows)
	if got == nil || got.Total != len(rows) || !slices.Equal(got.ByID, want) || !slices.Equal(got.Rows, rows) {
		t.Fatalf("unexpected breakdown %+v", got)
	}
}

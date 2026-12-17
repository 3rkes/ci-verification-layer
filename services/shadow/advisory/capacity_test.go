package advisory

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/3rkes/ci-verification-layer/api/adapter"
	"github.com/3rkes/ci-verification-layer/services/shadow"
)

func TestBuildOmittedCapacity(t *testing.T) {
	d := adapter.Decision{
		Change: adapter.Change{Repo: "synthetic", PR: "1140", BaseSHA: strings.Repeat("a", 40), HeadSHA: strings.Repeat("b", 40)},
		Runner: "go", InventoryID: "suite", DecisionID: "current",
	}
	a := shadow.TestResult{TestID: "A", Outcome: shadow.Failed}
	retry := shadow.TestResult{TestID: "A", Outcome: shadow.Failed, Flaky: true}
	b := shadow.TestResult{TestID: "B", Outcome: shadow.Failed, Flaky: true}
	spaced := shadow.TestResult{TestID: "A ", Outcome: shadow.Failed, Flaky: true}
	pass := shadow.TestResult{TestID: "A", Outcome: shadow.Passed}
	selected := []string{"X", "Y"}
	for _, tc := range []struct {
		name      string
		inventory uint64
		results   []shadow.TestResult
		verified  bool
		count     uint64
		complete  bool
	}{
		{"failed retries then pass", 3, []shadow.TestResult{a, retry, pass}, true, 2, true},
		{"two omitted IDs", 3, []shadow.TestResult{a, b, pass}, true, 2, false},
		{"all selected", 2, []shadow.TestResult{a}, true, 1, false},
		{"interleaved retries", 3, []shadow.TestResult{a, b, retry, pass, b}, true, 4, false},
		{"room for both", 4, []shadow.TestResult{a, b}, true, 2, true},
		{"opaque whitespace", 3, []shadow.TestResult{a, spaced}, true, 2, false},
		{"partial", 4, []shadow.TestResult{a, b}, false, 2, false},
		{"large inventory", 1<<63 + 5, []shadow.TestResult{a, b}, true, 2, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			full := append(slices.Clone(tc.results), shadow.TestResult{TestID: "X", Outcome: shadow.Failed}, shadow.TestResult{TestID: "Y", Outcome: shadow.Passed})
			rows, err := shadow.ComputeMisses(selected, full)
			if err != nil {
				t.Fatal(err)
			}
			evidence := Comparison{Decision: d, Complete: tc.verified, Misses: rows}
			before := evidence
			before.Misses = slices.Clone(rows)
			got, err := Build(d, uint64(len(selected)), tc.inventory, &evidence)
			want := adapter.Summary{Decision: d, Selected: 2, Inventory: tc.inventory, ObservedMisses: tc.count, ComparisonComplete: tc.complete}
			if err != nil || got != want {
				t.Fatalf("Build = %+v, %v; want %+v", got, err, want)
			}
			if !reflect.DeepEqual(before, evidence) {
				t.Fatalf("changed evidence from %+v to %+v", before, evidence)
			}
		})
	}
	t.Run("invalid counts", func(t *testing.T) {
		got, err := Build(d, 2, 1, &Comparison{Decision: d, Complete: true, Misses: []shadow.Miss{{TestID: "A"}}})
		if err == nil || got != (adapter.Summary{}) {
			t.Fatalf("Build = %+v, %v; want zero summary and error", got, err)
		}
	})
}

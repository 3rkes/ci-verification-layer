package advisory

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/3rkes/ci-verification-layer/api/adapter"
	"github.com/3rkes/ci-verification-layer/services/shadow"
)

func inventoryDecision() adapter.Decision {
	return adapter.Decision{
		Change: adapter.Change{Repo: "synthetic", PR: "1171", BaseSHA: strings.Repeat("a", 40), HeadSHA: strings.Repeat("b", 40)},
		Runner: "go", InventoryID: "suite", DecisionID: "current",
	}
}

func TestBuildForInventoryMembership(t *testing.T) {
	d := inventoryDecision()
	ids := []string{"a", "A ", "A", "B"}
	selected := []string{"a", "A "}
	zero := []shadow.TestResult{
		{TestID: "a", Outcome: shadow.Failed},
		{TestID: "A ", Outcome: shadow.Failed},
		{TestID: "A", Outcome: shadow.Passed},
		{TestID: "B", Outcome: shadow.Passed},
	}
	positive := []shadow.TestResult{
		zero[0], zero[1],
		{TestID: "B", Outcome: shadow.Failed},
		{TestID: "A", Outcome: shadow.Failed},
		{TestID: "A", Outcome: shadow.Failed, Flaky: true},
		zero[2],
	}
	for _, tc := range []struct {
		name           string
		ids, selection []string
		results        []shadow.TestResult
		verified       bool
		count          uint64
		complete       bool
	}{
		{"zero", ids, selected, zero, true, 0, true},
		{"partial", ids, selected, positive, false, 3, false},
		{"complete with retries", ids, selected, positive, true, 3, true},
		{"selected by case swap", ids, []string{"A", "A "}, positive, true, 3, false},
		{"selected by space swap", ids, []string{"a", "A"}, positive, true, 3, false},
		{"foreign miss", []string{"a", "A ", "C", "B"}, selected, positive, true, 3, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows, err := shadow.ComputeMisses(selected, tc.results)
			if err != nil {
				t.Fatal(err)
			}
			inv := adapter.Inventory{Decision: d, TestIDs: slices.Clone(tc.ids)}
			selection := slices.Clone(tc.selection)
			evidence := Comparison{Decision: d, Complete: tc.verified, Misses: slices.Clone(rows)}
			got, err := BuildForInventory(inv, selection, &evidence)
			want := adapter.Summary{Decision: d, Selected: 2, Inventory: 4, ObservedMisses: tc.count, ComparisonComplete: tc.complete}
			if err != nil || got != want {
				t.Fatalf("got %+v, %v; want %+v", got, err, want)
			}
			if !slices.Equal(inv.TestIDs, tc.ids) || !slices.Equal(selection, tc.selection) ||
				!reflect.DeepEqual(evidence, Comparison{Decision: d, Complete: tc.verified, Misses: rows}) {
				t.Fatal("modified inventory, selection or evidence")
			}
		})
	}
}

func TestBuildForInventoryEvidence(t *testing.T) {
	d := inventoryDecision()
	inv := adapter.Inventory{Decision: d, TestIDs: []string{"A"}}
	stale := d
	stale.DecisionID = "old"
	rows := []shadow.Miss{{TestID: "A"}}
	for _, tc := range []struct {
		name     string
		evidence *Comparison
		count    uint64
		complete bool
	}{
		{"absent", nil, 0, false},
		{"stale", &Comparison{Decision: stale, Complete: true, Misses: rows}, 0, false},
		{"unknown", &Comparison{Decision: d, Complete: true}, 0, false},
		{"known empty", &Comparison{Decision: d, Complete: true, Misses: []shadow.Miss{}}, 0, true},
		{"all omitted", &Comparison{Decision: d, Complete: true, Misses: rows}, 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := BuildForInventory(inv, []string{}, tc.evidence)
			want := adapter.Summary{Decision: d, Inventory: 1, ObservedMisses: tc.count, ComparisonComplete: tc.complete}
			if err != nil || got != want {
				t.Fatalf("got %+v, %v; want %+v", got, err, want)
			}
		})
	}
}

func TestBuildForInventoryInvalidInputs(t *testing.T) {
	d := inventoryDecision()
	bad := d
	bad.Change.HeadSHA = "short"
	ids := []string{"A", "B"}
	for _, tc := range []struct {
		name          string
		decision      adapter.Decision
		ids, selected []string
	}{
		{"missing inventory", d, nil, []string{}},
		{"empty inventory", d, []string{}, []string{}},
		{"missing selection", d, ids, nil},
		{"blank inventory ID", d, []string{"A", " \t"}, []string{"A"}},
		{"duplicate inventory ID", d, []string{"A", "A"}, []string{"A"}},
		{"blank selection ID", d, ids, []string{" "}},
		{"duplicate selection ID", d, ids, []string{"A", "A"}},
		{"outside inventory", d, ids, []string{"A "}},
		{"invalid decision", bad, ids, []string{"A"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inv := adapter.Inventory{Decision: tc.decision, TestIDs: tc.ids}
			got, err := BuildForInventory(inv, tc.selected, nil)
			if err == nil || got != (adapter.Summary{}) {
				t.Fatalf("got %+v, %v; want zero summary and error", got, err)
			}
		})
	}
}

package advisory

import (
	"strings"
	"testing"

	"github.com/3rkes/ci-verification-layer/api/adapter"
	"github.com/3rkes/ci-verification-layer/services/shadow"
)

func TestBuildEvidenceBinding(t *testing.T) {
	requested := adapter.Decision{
		Change: adapter.Change{Repo: "synthetic", PR: "18", BaseSHA: strings.Repeat("a", 40), HeadSHA: strings.Repeat("b", 40)},
		Runner: "go", InventoryID: "suite-1", DecisionID: "decision-1",
	}
	misses := []shadow.Miss{{TestID: "omitted-a"}, {TestID: "omitted-b"}}
	for _, tc := range []struct {
		name   string
		change func(*adapter.Decision)
	}{
		{"matching", nil},
		{"repo", func(d *adapter.Decision) { d.Change.Repo = "other" }},
		{"PR", func(d *adapter.Decision) { d.Change.PR = "19" }},
		{"base SHA", func(d *adapter.Decision) { d.Change.BaseSHA = strings.Repeat("c", 40) }},
		{"runner", func(d *adapter.Decision) { d.Runner = "pytest" }},
		{"inventory ID", func(d *adapter.Decision) { d.InventoryID = "suite-2" }},
	} {
		for _, state := range []struct {
			name     string
			complete bool
		}{{"complete", true}, {"partial", false}} {
			t.Run(tc.name+"/"+state.name, func(t *testing.T) {
				evidence := Comparison{Decision: requested, Complete: state.complete, Misses: misses}
				want := adapter.Summary{Decision: requested, Selected: 1, Inventory: 3}
				if tc.change != nil {
					tc.change(&evidence.Decision)
				} else {
					want.ObservedMisses = 2
					want.ComparisonComplete = state.complete
				}
				got, err := Build(requested, 1, 3, &evidence)
				if err != nil || got != want {
					t.Fatalf("Build returned %+v, %v; want %+v", got, err, want)
				}
			})
		}
	}
}

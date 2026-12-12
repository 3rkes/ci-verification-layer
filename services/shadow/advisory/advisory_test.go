package advisory

import (
	"strings"
	"testing"

	"github.com/3rkes/ci-verification-layer/api/adapter"
	"github.com/3rkes/ci-verification-layer/services/shadow"
)

func TestPayloadGoldens(t *testing.T) {
	d := adapter.Decision{
		Change: adapter.Change{Repo: "synthetic", PR: "18", BaseSHA: strings.Repeat("a", 40), HeadSHA: strings.Repeat("b", 40)},
		Runner: "go", InventoryID: "suite-1", DecisionID: "decision-1",
	}
	stale := d
	stale.Change.HeadSHA = strings.Repeat("c", 40)
	other := d
	other.DecisionID = "decision-2"

	// Two distinct failed executions followed by a passing retry.
	misses, err := shadow.ComputeMisses([]string{"selected"}, []shadow.TestResult{
		{TestID: "omitted", Outcome: shadow.Failed},
		{TestID: "omitted", Outcome: shadow.Failed, Flaky: true},
		{TestID: "omitted", Outcome: shadow.Passed},
		{TestID: "selected", Outcome: shadow.Passed},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name     string
		evidence *Comparison
		count    uint64
		complete bool
	}{
		{"verified zero", &Comparison{d, true, []shadow.Miss{}}, 0, true},
		{"confirmed misses and retries", &Comparison{d, true, misses}, 2, true},
		{"stale head", &Comparison{stale, true, misses}, 0, false},
		{"different decision on same head", &Comparison{other, true, misses}, 0, false},
		{"partial lower bound", &Comparison{d, false, misses}, 2, false},
		{"partial empty", &Comparison{d, false, []shadow.Miss{}}, 0, false},
		{"missing rows", &Comparison{d, true, nil}, 0, false},
		{"unknown evidence", nil, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Build(d, 1, 2, tc.evidence)
			want := adapter.Summary{Decision: d, Selected: 1, Inventory: 2, ObservedMisses: tc.count, ComparisonComplete: tc.complete}
			if err != nil || got != want {
				t.Fatalf("Build returned %+v, %v; want %+v", got, err, want)
			}
		})
	}
}

func TestRejectMutableHead(t *testing.T) {
	d := adapter.Decision{Change: adapter.Change{Repo: "synthetic", PR: "18", BaseSHA: strings.Repeat("a", 40), HeadSHA: "main"},
		Runner: "go", InventoryID: "suite-1", DecisionID: "decision-1"}
	if _, err := Build(d, 1, 2, nil); err == nil {
		t.Fatal("accepted a branch name as an immutable head")
	}
}

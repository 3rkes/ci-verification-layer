package advisory

import (
	"strings"
	"testing"

	"github.com/3rkes/ci-verification-layer/api/adapter"
	"github.com/3rkes/ci-verification-layer/services/shadow"
)

func TestBuildDecisionValidation(t *testing.T) {
	valid := adapter.Decision{
		Change: adapter.Change{Repo: "synthetic", PR: "18", BaseSHA: strings.Repeat("a", 40), HeadSHA: strings.Repeat("b", 40)},
		Runner: "go", InventoryID: "suite-1", DecisionID: "decision-1",
	}
	for _, tc := range []struct {
		name  string
		field func(*adapter.Decision) *string
	}{
		{"repo", func(d *adapter.Decision) *string { return &d.Change.Repo }},
		{"PR", func(d *adapter.Decision) *string { return &d.Change.PR }},
		{"BaseSHA", func(d *adapter.Decision) *string { return &d.Change.BaseSHA }},
		{"runner", func(d *adapter.Decision) *string { return &d.Runner }},
		{"InventoryID", func(d *adapter.Decision) *string { return &d.InventoryID }},
		{"DecisionID", func(d *adapter.Decision) *string { return &d.DecisionID }},
	} {
		t.Run(tc.name+"/blank", func(t *testing.T) {
			d := valid
			*tc.field(&d) = " \t\n\u2003"
			for _, evidence := range []*Comparison{nil, {Decision: d, Complete: true, Misses: []shadow.Miss{}}} {
				if got, err := Build(d, 1, 3, evidence); err == nil || got != (adapter.Summary{}) {
					t.Errorf("Build with evidence %+v returned %+v, %v, want zero summary and error", evidence, got, err)
				}
			}
		})
		t.Run(tc.name+"/opaque", func(t *testing.T) {
			d := valid
			field := tc.field(&d)
			*field = " " + *field + " "
			evidence := &Comparison{Decision: valid, Complete: true, Misses: []shadow.Miss{{TestID: "a"}, {TestID: "b"}}}
			want := adapter.Summary{Decision: d, Selected: 1, Inventory: 3}
			if got, err := Build(d, 1, 3, evidence); err != nil || got != want {
				t.Errorf("different decision returned %+v, %v, want %+v", got, err, want)
			}
			evidence.Decision = d
			want.ObservedMisses = 2
			for _, complete := range []bool{false, true} {
				evidence.Complete = complete
				want.ComparisonComplete = complete
				if got, err := Build(d, 1, 3, evidence); err != nil || got != want {
					t.Errorf("matching decision returned %+v, %v, want %+v", got, err, want)
				}
			}
		})
	}
}

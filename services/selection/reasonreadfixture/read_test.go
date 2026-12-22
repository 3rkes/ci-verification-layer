package reasonreadfixture_test

import (
	"fmt"
	"math"
	"reflect"
	"testing"

	e "github.com/3rkes/ci-verification-layer/services/selection/reasonevidence"
	"github.com/3rkes/ci-verification-layer/services/selection/reasonreadfixture"
)

type fakeReader map[e.DecisionID]map[e.TestID]e.Reason

func (fakeReader) Save(e.DecisionID, []e.TestID, map[e.TestID]e.Reason) error {
	panic("unexpected fixture write")
}

func (f fakeReader) Lookup(d e.DecisionID, id e.TestID) (e.Reason, error) {
	if reason, ok := f[d][id]; ok {
		return reason, nil
	}
	return e.Reason{}, fmt.Errorf("missing synthetic evidence for %s/%s", d, id)
}

func TestDecisionScopedReasonReads(t *testing.T) {
	score := 0.25
	rule := e.Reason{Rule: e.OutsideGraph}
	model := e.Reason{Rule: e.ModelScore, Score: &score}
	reader := fakeReader{"first": {"shared": rule, "extra": model}, "second": {"shared": model}}
	first := reasonreadfixture.Batch{Decision: "first", Tests: []e.TestID{"shared", "extra"}}
	second := reasonreadfixture.Batch{Decision: "second", Tests: []e.TestID{"shared"}}

	t.Run("same test distinct decisions", func(t *testing.T) {
		for _, tc := range []struct {
			batch reasonreadfixture.Batch
			want  []e.Reason
		}{{first, []e.Reason{rule, model}}, {second, []e.Reason{model}}, {first, []e.Reason{rule, model}}} {
			got, err := reasonreadfixture.Read(reader, tc.batch.Decision, tc.batch)
			if err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatal("unexpected reasons for synthetic decision")
			}
		}
	})

	nan := math.NaN()
	reader["first"]["bad-rule"] = e.Reason{Rule: "synthetic-private-rule"}
	reader["first"]["bad-score"] = e.Reason{Rule: e.ModelScore, Score: &nan}
	for _, tc := range []struct {
		name                    string
		decision, batchDecision e.DecisionID
		tests                   []e.TestID
	}{
		{"wrong existing decision", "second", "first", []e.TestID{"shared"}},
		{"absent decision", "missing", "missing", []e.TestID{"shared"}},
		{"missing after valid", "first", "first", []e.TestID{"shared", "missing"}},
		{"unknown rule after valid", "first", "first", []e.TestID{"shared", "bad-rule"}},
		{"invalid score after valid", "first", "first", []e.TestID{"shared", "bad-score"}},
		{"duplicate key", "first", "first", []e.TestID{"shared", "shared"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := reasonreadfixture.Read(reader, tc.decision, reasonreadfixture.Batch{Decision: tc.batchDecision, Tests: tc.tests})
			if err != e.ErrFullSuite || got != nil {
				t.Fatal("expected only the generic full-suite error")
			}
		})
	}
}

package confidence

import (
	"math"
	"reflect"
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/reasonevidence"
)

func number(x float64) *float64 { return &x }

func TestSyntheticEvidence(t *testing.T) {
	ids := []string{"covered", "recent", "pinned", "model-run", "graph-skip", "model-skip"}
	coverage := map[string]bool{}
	safety := Safety{Required: map[string]bool{}}
	votes := map[string]Proposal{}
	graph := Proposal{Reason: reasonevidence.Reason{Rule: reasonevidence.OutsideGraph}}
	for _, id := range ids {
		coverage[id] = id == "covered"
		safety.Required[id] = id == "recent" || id == "pinned"
		votes[id] = graph
	}
	votes["model-run"] = Proposal{Run: true}
	score := number(.07)
	votes["model-skip"] = Proposal{Reason: reasonevidence.Reason{Rule: reasonevidence.ModelScore, Score: score}}
	eval := func(value, cutoff *float64) Decision { return Evaluate(ids, coverage, safety, votes, value, cutoff) }
	for _, boundary := range []float64{0, .8, 1} {
		got := eval(&boundary, &boundary)
		if got.FullSuite || !reflect.DeepEqual(got.Selected, ids[:4]) || len(got.Skipped) != 2 || got.Skipped["graph-skip"] != graph.Reason || !reflect.DeepEqual(got.Skipped["model-skip"], votes["model-skip"].Reason) || got.Skipped["model-skip"].Score == score {
			t.Fatalf("boundary %v: %+v", boundary, got)
		}
	}
	check := func(got Decision, reason string) {
		t.Helper()
		if !got.FullSuite || got.FallbackReason != reason || len(got.Selected) != 0 || len(got.Skipped) != 0 {
			t.Errorf("got %+v, want full suite (%s)", got, reason)
		}
	}
	check(eval(number(math.Nextafter(.8, 0)), number(.8)), "low_confidence")
	for _, bad := range []*float64{nil, number(math.NaN()), number(math.Inf(1)), number(math.Inf(-1)), number(-.01), number(1.01)} {
		votes["model-skip"] = graph
		check(eval(bad, number(0)), "missing_evidence")
		check(eval(number(1), bad), "missing_evidence")
		votes["model-skip"] = Proposal{Reason: reasonevidence.Reason{Rule: reasonevidence.ModelScore, Score: bad}}
		check(eval(number(1), number(0)), "missing_evidence")
	}
	votes["model-skip"] = graph
	delete(coverage, "covered")
	check(eval(number(1), number(0)), "missing_evidence")
	coverage["covered"] = true
	delete(safety.Required, "recent")
	check(eval(number(1), number(0)), "missing_evidence")
	safety.Required["recent"] = true
	delete(votes, "pinned")
	votes["unknown"] = graph
	check(eval(number(1), number(0)), "missing_evidence")
	safety.FullSuite = true
	check(eval(nil, nil), "unsafe_change")
}

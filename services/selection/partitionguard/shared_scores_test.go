package partitionguard_test

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/partition"
	"github.com/3rkes/ci-verification-layer/services/selection/partitionguard"
	"github.com/3rkes/ci-verification-layer/services/selection/reasonevidence"
)

func sharedScorePair(t *testing.T, caller *float64, reverse bool) (partitionguard.Result, partitionguard.Result) {
	t.Helper()
	inventory := ids{"run", "a", "rule", "b"}
	selected := ids{"run"}
	model := partition.Reason{Rule: reasonevidence.ModelScore, Score: caller}
	skipped := skips{
		{ID: "a", Reason: model},
		{ID: "rule", Reason: partition.Reason{Rule: reasonevidence.OutsideGraph}},
		{ID: "b", Reason: model},
	}
	if reverse {
		slices.Reverse(skipped)
	}
	first := partitionguard.Prepare(inventory, selected, skipped)
	second := partitionguard.Prepare(inventory, selected, skipped)
	checkSharedScores(t, first, 0.25, 0.25)
	checkSharedScores(t, second, 0.25, 0.25)
	return first, second
}

func checkSharedScores(t *testing.T, got partitionguard.Result, a, b float64) {
	t.Helper()
	want := map[partition.TestID]partition.Reason{
		"a":    {Rule: reasonevidence.ModelScore, Score: &a},
		"b":    {Rule: reasonevidence.ModelScore, Score: &b},
		"rule": {Rule: reasonevidence.OutsideGraph},
	}
	if got.FullSuite || !slices.Equal(got.Selected, ids{"run"}) || len(got.Skipped) != len(want) {
		t.Fatalf("unexpected partition: %+v", got)
	}
	for _, skip := range got.Skipped {
		reason, ok := want[skip.ID]
		if !ok || !reflect.DeepEqual(skip.Reason, reason) {
			t.Fatalf("unexpected or duplicate skip for %q: %+v, want %+v", skip.ID, skip.Reason, reason)
		}
		delete(want, skip.ID)
	}
}

func TestPrepareSharedScoreIsolation(t *testing.T) {
	for _, tc := range []struct {
		name    string
		reverse bool
	}{
		{"forward", false}, {"reverse", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caller := 0.25
			first, second := sharedScorePair(t, &caller, tc.reverse)
			for _, skip := range first.Skipped {
				if skip.ID == "a" {
					*skip.Reason.Score = 0.5
				}
			}
			checkSharedScores(t, first, 0.5, 0.25)
			checkSharedScores(t, second, 0.25, 0.25)
			if caller != 0.25 {
				t.Fatalf("caller score = %v, want 0.25", caller)
			}
		})
	}
}

func TestPrepareSharedScoreWireIsolation(t *testing.T) {
	caller := 0.25
	untouched, modified := sharedScorePair(t, &caller, false)
	caller = 0.75
	for _, skip := range modified.Skipped {
		if skip.ID == "b" {
			*skip.Reason.Score = 0.5
		}
	}
	for _, tc := range []struct {
		name   string
		result partitionguard.Result
		b      float64
	}{
		{"untouched", untouched, 0.25}, {"modified", modified, 0.5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := json.Marshal(tc.result)
			if err != nil {
				t.Fatal(err)
			}
			var wire struct {
				FullSuite *bool    `json:"full_suite"`
				Selected  []string `json:"selected"`
				Skipped   []struct {
					ID     string
					Reason map[string]any
				} `json:"skipped"`
			}
			if err := json.Unmarshal(data, &wire); err != nil {
				t.Fatal(err)
			}
			if wire.FullSuite == nil || *wire.FullSuite || !slices.Equal(wire.Selected, []string{"run"}) || len(wire.Skipped) != 3 {
				t.Fatalf("unexpected wire partition: %s", data)
			}
			byID := make(map[string]map[string]any)
			for _, skip := range wire.Skipped {
				byID[skip.ID] = skip.Reason
			}
			want := map[string]map[string]any{
				"a":    {"rule": "model_score", "score": 0.25},
				"b":    {"rule": "model_score", "score": tc.b},
				"rule": {"rule": "outside_coverage_and_import_graph"},
			}
			if !reflect.DeepEqual(byID, want) {
				t.Fatalf("wire reasons = %v, want %v", byID, want)
			}
		})
	}
}

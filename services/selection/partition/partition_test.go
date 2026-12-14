package partition_test

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/partition"
	"github.com/3rkes/ci-verification-layer/services/selection/reasonevidence"
)

func TestValidate(t *testing.T) {
	type ids = []partition.TestID
	type skips = []partition.Skip
	graph := partition.Reason{Rule: reasonevidence.OutsideGraph}
	inventory := ids{"a", "b", "c"}
	for _, tc := range []struct {
		name                string
		inventory, selected ids
		skipped             skips
		valid               bool
	}{
		{"mixed", inventory, ids{"c"}, skips{{ID: "b", Reason: graph}, {ID: "a", Reason: graph}}, true},
		{"all selected", inventory, ids{"b", "a", "c"}, nil, true},
		{"exact distinct IDs", ids{"A", "a", " a"}, ids{" a", "a", "A"}, nil, true},
		{"empty", nil, nil, nil, false},
		{"all skipped", ids{"a"}, nil, skips{{ID: "a", Reason: graph}}, false},
		{"duplicate inventory", ids{"a", "a"}, ids{"a"}, skips{{ID: "b", Reason: graph}}, false},
		{"duplicate selected", inventory, ids{"a", "a"}, skips{{ID: "b", Reason: graph}}, false},
		{"duplicate skipped", inventory, ids{"a"}, skips{{ID: "b", Reason: graph}, {ID: "b", Reason: graph}}, false},
		{"overlap", inventory, ids{"a", "b"}, skips{{ID: "b", Reason: graph}}, false},
		{"unknown selected", inventory, ids{"a", "B", "c"}, nil, false},
		{"unknown skipped", inventory, ids{"a", "b"}, skips{{ID: " c", Reason: graph}}, false},
		{"incomplete", inventory, ids{"a"}, skips{{ID: "b", Reason: graph}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			check(t, partition.Validate(tc.inventory, tc.selected, tc.skipped), tc.valid)
		})
	}
	for _, id := range []partition.TestID{"", "  ", "a\nb", "\xff", partition.TestID(strings.Repeat("a", 1025))} {
		check(t, partition.Validate(ids{id}, ids{id}, nil), false)
	}
}

func TestReasons(t *testing.T) {
	score := func(v float64) *float64 { return &v }
	for _, tc := range []struct {
		rule  string
		score *float64
		valid bool
	}{
		{reasonevidence.ModelScore, score(0), true},
		{reasonevidence.ModelScore, score(1), true},
		{"", nil, false}, {"unknown", nil, false}, {reasonevidence.OutsideGraph, score(0), false},
		{reasonevidence.ModelScore, nil, false}, {reasonevidence.ModelScore, score(-0.01), false},
		{reasonevidence.ModelScore, score(1.01), false}, {reasonevidence.ModelScore, score(math.NaN()), false},
		{reasonevidence.ModelScore, score(math.Inf(1)), false},
	} {
		skip := partition.Skip{ID: "b", Reason: partition.Reason{Rule: tc.rule, Score: tc.score}}
		check(t, partition.Validate([]partition.TestID{"a", "b"}, []partition.TestID{"a"}, []partition.Skip{skip}), tc.valid)
	}
}

func check(t *testing.T, err error, valid bool) {
	t.Helper()
	if valid && err != nil || !valid && !errors.Is(err, reasonevidence.ErrFullSuite) {
		t.Fatalf("valid=%v, got %v", valid, err)
	}
}

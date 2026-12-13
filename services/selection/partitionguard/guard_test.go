package partitionguard_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/partition"
	"github.com/3rkes/ci-verification-layer/services/selection/partitionguard"
	"github.com/3rkes/ci-verification-layer/services/selection/reasonevidence"
)

type ids = []partition.TestID
type skips = []partition.Skip

func TestPrepare(t *testing.T) {
	inventory := ids{"a", "b", "c"}
	score := 0.25
	selected := ids{"c"}
	skipped := skips{
		{ID: "b", Reason: partition.Reason{Rule: reasonevidence.ModelScore, Score: &score}},
		{ID: "a", Reason: partition.Reason{Rule: reasonevidence.OutsideGraph}},
	}
	got := partitionguard.Prepare(inventory, selected, skipped)
	if got.FullSuite || !reflect.DeepEqual(got.Selected, selected) || !reflect.DeepEqual(got.Skipped, skipped) {
		t.Fatalf("mixed partition: %+v", got)
	}
	selected[0], skipped[0].ID, score = "foreign", "foreign", -1
	if got.Selected[0] != "c" || got.Skipped[0].ID != "b" || *got.Skipped[0].Reason.Score != 0.25 {
		t.Fatal("validated result changed with its inputs")
	}
	got = partitionguard.Prepare(inventory, inventory, nil)
	if got.FullSuite || !reflect.DeepEqual(got.Selected, inventory) || len(got.Skipped) != 0 {
		t.Fatalf("all selected: %+v", got)
	}
}

func TestPrepareRejects(t *testing.T) {
	inventory := ids{"a", "b", "c"}
	graph := partition.Reason{Rule: reasonevidence.OutsideGraph}
	b := partition.Skip{ID: "b", Reason: graph}
	c := partition.Skip{ID: "c", Reason: graph}
	// Removing only the overlapping skip from the first case gives a valid partition.
	t.Run("disjoint control", func(t *testing.T) {
		selected, skipped := ids{"a", "b"}, skips{c}
		got := partitionguard.Prepare(inventory, selected, skipped)
		if got.FullSuite || !reflect.DeepEqual(got.Selected, selected) || !reflect.DeepEqual(got.Skipped, skipped) {
			t.Fatalf("disjoint partition: %+v", got)
		}
	})
	for _, tc := range []struct {
		name                string
		inventory, selected ids
		skipped             skips
	}{
		{"overlap", inventory, ids{"a", "b"}, skips{b, c}},
		{"duplicate inventory", ids{"a", "b", "b"}, ids{"a"}, skips{b, c}},
		{"duplicate selected", inventory, ids{"a", "a"}, skips{c}},
		{"duplicate skipped", inventory, ids{"a"}, skips{b, b}},
		{"missing member", inventory, ids{"a"}, skips{b}},
		{"foreign selected", inventory, ids{"x"}, skips{b, c}},
		{"foreign skipped", inventory, ids{"a"}, skips{b, {ID: "x", Reason: graph}}},
		{"empty selected", ids{"b", "c"}, nil, skips{b, c}},
		{"empty inventory", nil, nil, nil},
		{"invalid ID", ids{" "}, ids{" "}, nil},
		{"missing final reason", inventory, ids{"a"}, skips{b, {ID: "c"}}},
		{"missing model score", inventory, ids{"a"}, skips{b, {ID: "c", Reason: partition.Reason{Rule: reasonevidence.ModelScore}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := partitionguard.Prepare(tc.inventory, tc.selected, tc.skipped)
			if !got.FullSuite || got.Selected != nil || got.Skipped != nil {
				t.Fatalf("partial result: %+v", got)
			}
			data, err := json.Marshal(got)
			if err != nil || string(data) != `{"full_suite":true}` {
				t.Fatalf("fallback JSON = %s, error = %v", data, err)
			}
		})
	}
}

package partitionguard_test

import (
	"errors"
	"math"
	"reflect"
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/partition"
	"github.com/3rkes/ci-verification-layer/services/selection/partitionguard"
	"github.com/3rkes/ci-verification-layer/services/selection/reasonevidence"
)

func publish1378(t *testing.T, store *reasonevidence.Memory, prepared partitionguard.Result) {
	t.Helper()
	if prepared.FullSuite {
		return
	}
	var omitted []partition.TestID
	reasons := make(map[partition.TestID]partition.Reason)
	for _, skip := range prepared.Skipped {
		omitted = append(omitted, skip.ID)
		reasons[skip.ID] = skip.Reason
	}
	if err := store.Save("decision", omitted, reasons); err != nil {
		t.Fatal(err)
	}
}

func requireAbsent1378(t *testing.T, store *reasonevidence.Memory, ids ...partition.TestID) {
	t.Helper()
	for _, id := range ids {
		got, err := store.Lookup("decision", id)
		if !errors.Is(err, reasonevidence.ErrFullSuite) || got != (partition.Reason{}) {
			t.Fatalf("expected no evidence for %q, got %+v, %v", id, got, err)
		}
	}
}

func TestPrepareFrozenPublication1378(t *testing.T) {
	inventory := []partition.TestID{"run", "graph", "model", "other"}
	selected := []partition.TestID{"run", "other"}
	want := math.Nextafter(0.25, 1)
	score := want
	graph := partition.Reason{Rule: reasonevidence.OutsideGraph}
	skipped := []partition.Skip{
		{ID: "model", Reason: partition.Reason{Rule: reasonevidence.ModelScore, Score: &score}},
		{ID: "graph", Reason: graph},
	}
	prepared := partitionguard.Prepare(inventory, selected, skipped)
	inventory[1], selected[0], skipped[0].ID, score = "foreign", "model", "foreign", 1
	skipped[1].Reason = partition.Reason{}
	if prepared.FullSuite || !reflect.DeepEqual(prepared.Selected, []partition.TestID{"run", "other"}) ||
		!reflect.DeepEqual(prepared.Skipped, []partition.Skip{
			{ID: "model", Reason: partition.Reason{Rule: reasonevidence.ModelScore, Score: &want}},
			{ID: "graph", Reason: graph},
		}) {
		t.Fatalf("prepared partition changed: %+v", prepared)
	}

	var store reasonevidence.Memory
	publish1378(t, &store, prepared)
	*prepared.Skipped[0].Reason.Score = 0
	prepared.Skipped[1].ID = "run"
	for read := 1; read <= 2; read++ {
		got, err := store.Lookup("decision", "model")
		if err != nil || got.Rule != reasonevidence.ModelScore || got.Score == nil || *got.Score != want {
			t.Fatalf("model read %d: %+v, %v", read, got, err)
		}
		*got.Score = 0.75
		if got, err := store.Lookup("decision", "graph"); err != nil || got != graph {
			t.Fatalf("graph read %d: %+v, %v", read, got, err)
		}
		requireAbsent1378(t, &store, "run", "other", "foreign")
	}
}

func TestPrepareSubstitutionPreventsPublication1378(t *testing.T) {
	score := 0.25
	prepared := partitionguard.Prepare([]partition.TestID{"run", "graph", "model"}, []partition.TestID{"run"}, []partition.Skip{
		{ID: "graph", Reason: partition.Reason{Rule: reasonevidence.OutsideGraph}},
		{ID: "foreign", Reason: partition.Reason{Rule: reasonevidence.ModelScore, Score: &score}},
	})
	var store reasonevidence.Memory
	publish1378(t, &store, prepared)
	if !prepared.FullSuite || prepared.Selected != nil || prepared.Skipped != nil {
		t.Fatalf("expected full suite only, got %+v", prepared)
	}
	requireAbsent1378(t, &store, "run", "graph", "model", "foreign")
}

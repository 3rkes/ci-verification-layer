package reasonstorefs

import (
	"errors"
	"reflect"
	"testing"

	ev "github.com/3rkes/ci-verification-layer/services/selection/reasonevidence"
)

func TestPendingDecisionVisibility(t *testing.T) {
	dir := t.TempDir()
	writer := openTest(t, dir)
	shared := []ev.TestID{"alpha", "beta"}
	low, high := 0.125, 0.875
	if err := writer.Save("acknowledged", shared, map[ev.TestID]ev.Reason{
		"alpha": {Rule: ev.OutsideGraph},
		"beta":  {Rule: ev.ModelScore, Score: &low},
	}); err != nil {
		t.Fatal(err)
	}

	paused, release := make(chan struct{}), make(chan struct{})
	writer.checkpoint = func(published bool) error {
		if !published {
			close(paused)
			<-release
		}
		return nil
	}
	done := make(chan error, 1)
	go func() {
		done <- writer.Save("pending", shared, map[ev.TestID]ev.Reason{
			"alpha": {Rule: ev.ModelScore, Score: &high},
			"beta":  {Rule: ev.OutsideGraph},
		})
	}()

	checkReason := func(reader *Store, decision ev.DecisionID, id ev.TestID, want ev.Reason) {
		t.Helper()
		got, err := reader.Lookup(decision, id)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("Lookup(%q, %q) = %+v, %v; want %+v, nil", decision, id, got, err, want)
		}
	}
	checkAcknowledged := func(reader *Store) {
		t.Helper()
		score := 0.125
		checkReason(reader, "acknowledged", "alpha", ev.Reason{Rule: ev.OutsideGraph})
		checkReason(reader, "acknowledged", "beta", ev.Reason{Rule: ev.ModelScore, Score: &score})
	}

	select {
	case err := <-done:
		t.Fatalf("Save returned before the pre-link checkpoint: %v", err)
	case <-paused:
	}
	func() {
		defer func() {
			close(release)
			if err := <-done; err != nil {
				t.Fatalf("Save pending decision: %v", err)
			}
		}()
		reader := openTest(t, dir)
		for _, id := range []ev.TestID{"alpha", "beta"} {
			got, err := reader.Lookup("pending", id)
			if got != (ev.Reason{}) || !errors.Is(err, ev.ErrFullSuite) {
				t.Errorf("pending Lookup(%q) = %+v, %v; want zero reason and ErrFullSuite", id, got, err)
			}
		}
		checkAcknowledged(reader)
	}()

	reopened := openTest(t, dir)
	checkAcknowledged(reopened)
	score := 0.875
	checkReason(reopened, "pending", "alpha", ev.Reason{Rule: ev.ModelScore, Score: &score})
	checkReason(reopened, "pending", "beta", ev.Reason{Rule: ev.OutsideGraph})
}

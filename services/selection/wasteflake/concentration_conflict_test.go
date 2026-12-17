package wasteflake_test

import (
	"testing"

	wf "github.com/3rkes/ci-verification-layer/services/selection/wasteflake"
)

func TestFlakyConcentrationCoverageConflict1233(t *testing.T) {
	a1 := event("A", 1, 90)
	a2 := event("A", 2, 7)
	b1 := event("B", 1, 7)
	conflict := event("A", 1, 90)
	conflict.Coverage = []string{"private-other-path"}

	// check also reverses each order, placing the variant first, middle and last among A1 rows.
	checkOrders := func(t *testing.T, variant wf.Observation, want wf.FlakyConcentration) {
		t.Helper()
		events, labels := batches(a1, a1, a2, b1, variant)
		check(t, events, labels, want)
		events, labels = batches(a1, a2, variant, b1, a1)
		check(t, events, labels, want)
	}

	t.Run("coverage disagreement preserves A2 and B1", func(t *testing.T) {
		checkOrders(t, conflict, wf.FlakyConcentration{
			MeasuredGroups: 2, Incomplete: true,
			MaximumMS: duration(7), MaximumStatus: wf.SubtotalMeasured, GroupsAtMaximum: 2,
			KnownFlakyMS: duration(14), TotalStatus: wf.SubtotalMeasured,
		})
	})
	t.Run("identical coverage counts A1 once", func(t *testing.T) {
		checkOrders(t, event("A", 1, 90), wf.FlakyConcentration{
			MeasuredGroups: 2,
			MaximumMS:      duration(97), MaximumStatus: wf.SubtotalMeasured, GroupsAtMaximum: 1,
			KnownFlakyMS: duration(104), TotalStatus: wf.SubtotalMeasured,
		})
	})
}

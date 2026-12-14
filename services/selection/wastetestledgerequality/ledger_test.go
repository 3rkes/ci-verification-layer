package wastetestledgerequality

import (
	"maps"
	"testing"
)

// The attempt is part of the identity even if the job and duration match.
type jobAttempt struct {
	job     string
	attempt int
}

type attribution struct {
	jobAttempt
	claimedSeconds   int
	flaky, unrelated bool
}

type partition struct {
	observed, flakyOnly, unrelatedOnly, both, uncategorized, unknown int
	union, outside                                                   int
}

// Compare every identity and duration before classifying observed seconds.
// A claim binds only to the same observed attempt and duration.
func reconcile(expected, observed map[jobAttempt]int, claims []attribution) (partition, bool) {
	if !maps.Equal(expected, observed) {
		return partition{}, false
	}
	bound := make(map[jobAttempt]attribution)
	for _, claim := range claims {
		if seconds, ok := observed[claim.jobAttempt]; ok && seconds == claim.claimedSeconds {
			labels := bound[claim.jobAttempt]
			labels.flaky = labels.flaky || claim.flaky
			labels.unrelated = labels.unrelated || claim.unrelated
			bound[claim.jobAttempt] = labels
		}
	}
	var result partition
	for id, seconds := range observed {
		result.observed += seconds
		label, ok := bound[id]
		switch {
		case !ok:
			result.unknown += seconds
		case label.flaky && label.unrelated:
			result.both += seconds
		case label.flaky:
			result.flakyOnly += seconds
		case label.unrelated:
			result.unrelatedOnly += seconds
		default:
			result.uncategorized += seconds
		}
	}
	result.union = result.flakyOnly + result.unrelatedOnly + result.both
	result.outside = result.uncategorized + result.unknown
	return result, true
}

func TestIndependentObservedWork(t *testing.T) {
	expected := map[jobAttempt]int{
		{"amber", 1}: 4, {"blue", 1}: 6, {"coral", 2}: 8,
		{"dune", 1}: 10, {"elm", 1}: 7,
	}
	observed := map[jobAttempt]int{
		{"elm", 1}: 7, {"dune", 1}: 10, {"coral", 2}: 8,
		{"blue", 1}: 6, {"amber", 1}: 4,
	}
	claims := []attribution{
		{jobAttempt{"amber", 1}, 4, true, false},
		{jobAttempt{"blue", 1}, 6, false, true},
		{jobAttempt{"coral", 2}, 8, true, false},
		{jobAttempt{"coral", 2}, 8, false, true},
		{jobAttempt{"dune", 1}, 10, false, false},
		{jobAttempt{"elm", 2}, 7, true, true},
		{jobAttempt{"unregistered", 1}, 90, false, true},
	}
	t.Run("overlap_and_unbound_attempt", func(t *testing.T) {
		want := partition{observed: 35, flakyOnly: 4, unrelatedOnly: 6, both: 8,
			uncategorized: 10, unknown: 7, union: 18, outside: 17}
		if got, ok := reconcile(expected, observed, claims); !ok || got != want {
			t.Fatalf("got %+v, accepted %t; want %+v, accepted true", got, ok, want)
		}
	})
	t.Run("equal_total_identity_swap", func(t *testing.T) {
		swapped := maps.Clone(observed)
		delete(swapped, jobAttempt{"elm", 1})
		swapped[jobAttempt{"elm", 2}] = 7
		if got, ok := reconcile(expected, swapped, claims); ok || got != (partition{}) {
			t.Fatalf("accepted %t, partition %+v for substituted attempt", ok, got)
		}
	})
}

package wasteflake

import (
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func historyMS(n int64) *int64 { return &n }

func historyJob(job string, n int64) JobSummary {
	return JobSummary{
		Scope:  JobScope{"private-repo", "private-head", "private-run", "private-attempt", job},
		Status: SubtotalMeasured, KnownFlakyMS: historyMS(n),
	}
}

func checkHistory(t *testing.T, input []JobSummary, want HistoryRollup) {
	t.Helper()
	for range 2 {
		before := slices.Clone(input)
		for i, s := range before {
			if s.KnownFlakyMS != nil {
				before[i].KnownFlakyMS = historyMS(*s.KnownFlakyMS)
			}
		}
		got, err := RollupHistory("private-repo", input)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatal("unexpected history counts, status or subtotal")
		}
		if got.KnownFlakyMS != nil {
			*got.KnownFlakyMS = -1
		}
		if !reflect.DeepEqual(input, before) {
			t.Fatal("history mutated or aliased input")
		}
		slices.Reverse(input)
	}
}

func TestRollupHistoryDeliveriesAndReruns(t *testing.T) {
	rerun, other := historyJob("A", 5), historyJob("A", 2)
	rerun.Scope.RunAttemptID = "second"
	other.Scope.HeadSHA, other.Scope.RunID = "other-head", "other-run"
	first := []JobSummary{historyJob("A", 7), rerun, other}
	second := []JobSummary{historyJob("A", 7), historyJob("B", 3)}
	input := slices.Concat(first, second)
	want := HistoryRollup{Attempts: 3, Jobs: 4, Status: SubtotalMeasured, KnownFlakyMS: historyMS(17)}
	checkHistory(t, input, want)
	want.Conflicts, want.IncompleteAttempts, want.KnownFlakyMS = 1, 1, historyMS(10)
	checkHistory(t, append(input, historyJob("A", 8)), want)
}

func TestRollupHistoryExactScope(t *testing.T) {
	a, b, c := historyJob("A", 1), historyJob("A", 2), historyJob("A", 4)
	b.Scope.HeadSHA += " "
	c.Scope.RunID += " "
	checkHistory(t, []JobSummary{a, b, c}, HistoryRollup{Attempts: 3, Jobs: 3, Status: SubtotalMeasured, KnownFlakyMS: historyMS(7)})
}

func TestRollupHistoryPartialEvidence(t *testing.T) {
	partial, missing, overflow := historyJob("A", 6), historyJob("B", 0), historyJob("C", 0)
	partial.Incomplete = true
	missing.Status, missing.KnownFlakyMS = SubtotalUnavailable, nil
	overflow.Status, overflow.KnownFlakyMS = SubtotalOverflow, nil
	missing.Scope.RunID = "other"
	checkHistory(t, []JobSummary{partial}, HistoryRollup{Attempts: 1, Jobs: 1, IncompleteAttempts: 1, Status: SubtotalMeasured, KnownFlakyMS: historyMS(6)})
	checkHistory(t, []JobSummary{partial, missing, overflow}, HistoryRollup{Attempts: 2, Jobs: 3, IncompleteAttempts: 2, Status: SubtotalMeasured, KnownFlakyMS: historyMS(6)})
}

func TestRollupHistoryUnavailableAndZero(t *testing.T) {
	checkHistory(t, nil, HistoryRollup{Status: SubtotalUnavailable})
	missing := historyJob("A", 0)
	missing.Status, missing.KnownFlakyMS = SubtotalUnavailable, nil
	checkHistory(t, []JobSummary{missing}, HistoryRollup{Attempts: 1, Jobs: 1, IncompleteAttempts: 1, Status: SubtotalUnavailable})
	checkHistory(t, []JobSummary{historyJob("A", 0)}, HistoryRollup{Attempts: 1, Jobs: 1, Status: SubtotalMeasured, KnownFlakyMS: historyMS(0)})
}

func TestRollupHistoryCheckedSums(t *testing.T) {
	max, one, other := historyJob("A", math.MaxInt64), historyJob("B", 1), historyJob("A", 1)
	other.Scope.RunID = "other"
	checkHistory(t, []JobSummary{max, other}, HistoryRollup{Attempts: 2, Jobs: 2, Status: SubtotalOverflow})
	checkHistory(t, []JobSummary{max, one, other}, HistoryRollup{Attempts: 2, Jobs: 3, IncompleteAttempts: 1, OverflowedAttempts: 1, Status: SubtotalOverflow})
	checkHistory(t, []JobSummary{max, one, other, historyJob("A", 2)}, HistoryRollup{Attempts: 2, Jobs: 3, Conflicts: 1, IncompleteAttempts: 1, Status: SubtotalMeasured, KnownFlakyMS: historyMS(2)})
}

func TestRollupHistoryRejectsAtomically(t *testing.T) {
	valid := historyJob("private-job", 5)
	foreign, bad := valid, valid
	foreign.Scope.Repo += " "
	bad.Scope.RunID += "second"
	bad.KnownFlakyMS = historyMS(-1)
	for _, tc := range []struct {
		repo  string
		input []JobSummary
	}{
		{" \t", nil},
		{"private-repo", []JobSummary{valid, foreign}},
		{"private-repo", []JobSummary{valid, bad}},
	} {
		got, err := RollupHistory(tc.repo, tc.input)
		if err == nil || got != (HistoryRollup{}) || strings.Contains(err.Error(), "private-") {
			t.Fatal("expected atomic rejection without identifiers")
		}
	}
}

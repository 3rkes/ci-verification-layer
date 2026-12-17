package wasteflake

import (
	"math"
	"reflect"
	"testing"
)

func TestHistoryRoster1386Overflow(t *testing.T) {
	measured := func(attempt, job string, ms int64) JobSummary {
		return JobSummary{
			Scope:  JobScope{"repo", "head", "run", attempt, job},
			Status: SubtotalMeasured, KnownFlakyMS: &ms,
		}
	}
	for _, tc := range []struct {
		name, attempt                          string
		unexpectedAttempts, overflowedAttempts int
	}{
		{"same_attempt", "1", 0, 1},
		{"separate_attempt", "2", 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			expected := measured("1", "expected", 7)
			extra := measured(tc.attempt, "extra", math.MaxInt64)
			seven := int64(7)
			want := HistoryRosterRollup{
				RosterAvailable: true, UnexpectedJobs: 1, UnexpectedAttempts: tc.unexpectedAttempts,
				ExpectedTotalSupported: false,
				Submitted: HistoryRollup{
					Attempts: 1 + tc.unexpectedAttempts, Jobs: 2, Status: SubtotalOverflow,
					IncompleteAttempts: tc.overflowedAttempts, OverflowedAttempts: tc.overflowedAttempts,
				},
				Matched: HistoryRollup{Attempts: 1, Jobs: 1, Status: SubtotalMeasured, KnownFlakyMS: &seven},
			}
			for _, delivery := range []struct {
				name string
				jobs []JobSummary
			}{
				{"original", []JobSummary{expected, extra}},
				{"reversed", []JobSummary{extra, expected}},
				{"duplicates", []JobSummary{expected, extra, expected, extra}},
				{"reversed_duplicates", []JobSummary{extra, expected, extra, expected}},
			} {
				t.Run(delivery.name, func(t *testing.T) {
					got, err := RollupHistoryWithRoster("repo", delivery.jobs, []JobScope{expected.Scope})
					if err != nil {
						t.Fatal(err)
					}
					if !reflect.DeepEqual(got, want) {
						t.Fatalf("got %+v, want %+v", got, want)
					}
				})
			}
		})
	}
}

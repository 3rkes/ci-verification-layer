// From services/selection: go test -count=1 -v ./wasteretryconcurrency -run '^TestRetryConcurrency$'
package wasteretryconcurrency_test

import (
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/wasteflake"
	"github.com/3rkes/ci-verification-layer/services/selection/wasteoverlap"
)

func TestRetryConcurrency(t *testing.T) {
	a := wasteflake.Key{Repo: "synthetic/retry", HeadSHA: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", Runner: "pytest", RunID: "run1", RunAttemptID: "attempt1", TestID: "A", TestAttempt: 1}
	retry, b := a, a
	retry.TestAttempt = 2
	b.TestID = "B"
	span := func(start, end int64) wasteoverlap.Interval {
		return wasteoverlap.Interval{StartMS: &start, EndMS: &end}
	}
	for _, tc := range []struct {
		name                   string
		bSpan                  wasteoverlap.Interval
		wallMS                 int64
		wantOccupied, wantWall float64
	}{
		{"overlapping", span(4, 12), 18, 0.014, 0.018},
		{"adjacent", span(14, 22), 24, 0.020, 0.024},
	} {
		t.Run(tc.name, func(t *testing.T) {
			event := func(k wasteflake.Key, result string, ms int64) wasteflake.Observation {
				return wasteflake.Observation{Key: k, Result: result, DurationMS: &ms, ObservedAt: "2026-01-01T00:00:01Z"}
			}
			failure := event(a, "failed", 8)
			ledger := wasteflake.Attribute([]wasteflake.Observation{failure, event(retry, "passed", 4), event(b, "failed", 8), failure}, map[wasteflake.Key]string{a: "flaky", retry: "non_flaky", b: "flaky"})
			if ledger.Incomplete || ledger.KnownFlakyMS == nil || len(ledger.MissingIdentity) != 0 || len(ledger.Entries) != 3 {
				t.Fatalf("want complete ledger with three distinct attempts, got %+v", ledger)
			}
			if got := *ledger.KnownFlakyMS; got != 16 {
				t.Errorf("flaky time = %d ms, want 16", got)
			}

			spans := map[wasteflake.Key]wasteoverlap.Interval{a: span(0, 8), retry: span(10, 14), b: tc.bSpan}
			var intervals []wasteoverlap.Interval
			for key, entry := range ledger.Entries {
				interval, ok := spans[key]
				if !ok || entry == nil || len(entry.Observations) != 1 || entry.Observations[0].Key != key {
					t.Fatalf("unexpected attempt %+v with entry %+v", key, entry)
				}
				want := 0
				if key == a {
					want = 1
				}
				if entry.Redeliveries != want {
					t.Errorf("%+v redeliveries = %d, want %d", key, entry.Redeliveries, want)
				}
				intervals = append(intervals, interval)
			}
			report, err := wasteoverlap.Summarize(intervals, &tc.wallMS)
			if err != nil {
				t.Fatal(err)
			}
			if report.Assigned != 3 || report.Unassigned != 0 {
				t.Errorf("assigned/unassigned = %d/%d, want 3/0", report.Assigned, report.Unassigned)
			}
			check := func(name string, got *float64, want float64) {
				t.Helper()
				if got == nil {
					t.Errorf("%s seconds missing, want %g", name, want)
				} else if *got != want {
					t.Errorf("%s seconds = %g, want %g", name, *got, want)
				}
			}
			check("active", report.KnownActiveSeconds, 0.020)
			check("occupied", report.KnownOccupiedSeconds, tc.wantOccupied)
			check("wall", report.JobWallSeconds, tc.wantWall)
		})
	}
}

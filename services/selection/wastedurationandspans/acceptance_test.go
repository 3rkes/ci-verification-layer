// Run from services/selection:
// go test -count=1 -v ./wastedurationandspans -run '^TestDurationAndSpans$'
package wastedurationandspans

import (
	"reflect"
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/wasteflake"
	"github.com/3rkes/ci-verification-layer/services/selection/wasteoverlap"
)

func TestDurationAndSpans(t *testing.T) {
	ms := func(n int64) *int64 { return &n }
	a := wasteflake.Key{
		Repo: "synthetic/timing", HeadSHA: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		Runner: "go", RunID: "101", RunAttemptID: "1", TestID: "TestA", TestAttempt: 1,
	}
	b := a
	b.TestID = "TestB"
	classes := map[wasteflake.Key]string{a: "flaky", b: "flaky"}

	check := func(aEnd, bDuration *int64, incomplete bool, flakyMS int64, assigned int, seconds float64) (wasteflake.Report, wasteoverlap.Report) {
		t.Helper()
		events := []wasteflake.Observation{
			{Key: a, Result: "passed", ObservedAt: "2026-01-01T00:00:01Z", DurationMS: ms(13)},
			{Key: b, Result: "passed", ObservedAt: "2026-01-01T00:00:02Z", DurationMS: bDuration},
		}
		ledger := wasteflake.Attribute(events, classes)
		if len(ledger.Entries) != 2 || len(ledger.MissingIdentity) != 0 || ledger.Incomplete != incomplete ||
			ledger.KnownFlakyMS == nil || *ledger.KnownFlakyMS != flakyMS {
			t.Fatalf("want two entries, incomplete=%t and %d flaky ms, got %+v", incomplete, flakyMS, ledger)
		}

		// Only explicit offsets from this job establish interval coverage.
		spans := map[wasteflake.Key]wasteoverlap.Interval{
			a: {StartMS: ms(2), EndMS: aEnd},
			b: {StartMS: ms(20), EndMS: ms(27)},
		}
		var rows []wasteoverlap.Interval
		for _, event := range events {
			entry := ledger.Entries[event.Key]
			if entry == nil || !reflect.DeepEqual(entry.Observations, []wasteflake.Observation{event}) {
				t.Fatalf("unexpected ledger entry for %s: %+v", event.TestID, entry)
			}
			rows = append(rows, spans[event.Key])
		}
		report, err := wasteoverlap.Summarize(rows, ms(30))
		if err != nil {
			t.Fatal(err)
		}
		if report.Assigned != assigned || report.Unassigned != 2-assigned ||
			report.KnownActiveSeconds == nil || *report.KnownActiveSeconds != seconds ||
			report.KnownOccupiedSeconds == nil || *report.KnownOccupiedSeconds != seconds ||
			report.JobWallSeconds == nil || *report.JobWallSeconds != 0.030 {
			t.Fatalf("want %d assigned, %.3f active and occupied, 0.030 wall, got %+v", assigned, seconds, report)
		}
		return ledger, report
	}

	ledger, report := check(nil, nil, true, 13, 1, 0.007)
	withEnd, _ := check(ms(15), nil, true, 13, 2, 0.020)
	if !reflect.DeepEqual(withEnd, ledger) {
		t.Fatal("restoring only A's end changed the ledger")
	}
	_, withDuration := check(nil, ms(7), false, 20, 1, 0.007)
	if !reflect.DeepEqual(withDuration, report) {
		t.Fatal("restoring only B's duration changed interval coverage")
	}
}

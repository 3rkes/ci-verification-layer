// Run from services/selection:
// go test -count=1 -v ./wastesparseretries -run '^TestSparseRetries$'
package wastesparseretries

import (
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/wasteflake"
)

func TestSparseRetries(t *testing.T) {
	// One synthetic job. The ledger only describes the attempts we observed.
	key := func(attempt int) wasteflake.Key {
		return wasteflake.Key{
			Repo: "synthetic/retries", HeadSHA: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			Runner: "go", RunID: "101", RunAttemptID: "1",
			TestID: "TestExample", TestAttempt: attempt,
		}
	}
	event := func(attempt int, ms int64) wasteflake.Observation {
		return wasteflake.Observation{
			Key: key(attempt), DurationMS: &ms,
			Result: "passed", ObservedAt: "2026-01-01T00:00:00Z",
		}
	}
	a, b, c := event(2, 7), event(5, 11), event(9, 19)
	want := map[int]int64{2: 7, 5: 11, 9: 19}
	for _, order := range [][]wasteflake.Observation{
		{a, b, c}, {a, c, b}, {b, a, c}, {b, c, a}, {c, a, b}, {c, b, a},
	} {
		for _, classified := range []int{5, 3} {
			classes := map[wasteflake.Key]string{
				key(2): "non_flaky", key(classified): "flaky", key(9): "non_flaky",
			}
			got := wasteflake.Attribute(order, classes)
			t.Logf("order %d,%d,%d, flaky label on %d", order[0].TestAttempt, order[1].TestAttempt, order[2].TestAttempt, classified)
			if len(got.Entries) != len(want) || len(got.MissingIdentity) != 0 {
				t.Fatalf("unexpected ledger: %+v", got)
			}
			for attempt, ms := range want {
				entry := got.Entries[key(attempt)]
				if entry == nil || entry.Redeliveries != 0 || len(entry.Observations) != 1 {
					t.Fatalf("attempt %d: want one observation and no redeliveries, got %+v", attempt, entry)
				}
				obs := entry.Observations[0]
				if obs.Key != key(attempt) || obs.DurationMS == nil || *obs.DurationMS != ms {
					t.Fatalf("attempt %d: want original key and %d ms, got %+v", attempt, ms, obs)
				}
			}
			if classified == 3 {
				if !got.Incomplete || got.KnownFlakyMS != nil {
					t.Fatalf("absent attempt 3 must leave evidence incomplete with nil subtotal: %+v", got)
				}
			} else if got.KnownFlakyMS == nil || *got.KnownFlakyMS != 11 {
				t.Fatal("want exactly 11 ms attributed to attempt 5")
			}
		}
	}
}

package wasteflake_test

import (
	"testing"

	wf "github.com/3rkes/ci-verification-layer/services/selection/wasteflake"
)

func TestCountConflictsFieldOracle1286(t *testing.T) {
	const (
		result = 1 << iota
		timestamp
		duration
		coverage
		limit
	)
	event := func(id string, mask int) wf.Observation {
		e := wf.Observation{
			Key:    wf.Key{Repo: "example/widgets", HeadSHA: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", Runner: "pytest", RunID: "run-1", RunAttemptID: "attempt-1", TestID: id, TestAttempt: 1},
			Result: "passed", ObservedAt: "2026-01-01T00:00:00Z",
		}
		if mask&result != 0 {
			e.Result = "failed"
		}
		if mask&timestamp != 0 {
			e.ObservedAt = "2026-01-01T00:00:01Z"
		}
		if mask&duration != 0 {
			e.DurationMS = new(int64)
		}
		if mask&coverage != 0 {
			e.Coverage = []string{}
		}
		return e
	}
	oneIf := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	for a := 0; a < limit; a++ {
		for b := 0; b < limit; b++ {
			// The baseline has no bits set, so the union describes every
			// difference for this key, including changes shared by both variants.
			changed := a | b
			want := wf.ConflictCounts{
				ConflictingKeys: oneIf(changed != 0),
				Result:          oneIf(changed&result != 0),
				ObservedAt:      oneIf(changed&timestamp != 0),
				DurationMS:      oneIf(changed&duration != 0),
				Coverage:        oneIf(changed&coverage != 0),
			}
			variants := [3]int{0, a, b}
			for _, order := range [][3]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}} {
				events := []wf.Observation{
					event("target", variants[order[0]]), event("clean", limit-1),
					event("target", variants[order[1]]), event("target", variants[order[2]]),
					event("clean", limit-1), event("target", a),
				}
				check := func(want wf.ConflictCounts) {
					t.Helper()
					if got := wf.CountConflicts(wf.Attribute(events, nil).Entries); got != want {
						t.Fatalf("masks %04b/%04b order %v deliveries %d: got %+v, want %+v", a, b, order, len(events), got, want)
					}
				}
				check(want)

				// A second conflict contributes once even with three distinct values.
				other := event("other", duration|coverage)
				*other.DurationMS = 7
				other.Coverage = []string{"a.go"}
				events = append(events, event("other", 0), other, event("other", duration|coverage), other)
				combined := want
				combined.ConflictingKeys++
				combined.DurationMS++
				combined.Coverage++
				check(combined)
			}
		}
	}
}

// From services/selection:
// go test -count=1 -v ./wastepayloadconflict -run '^TestPayloadConflict$'
package wastepayloadconflict_test

import (
	"reflect"
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/wasteflake"
)

func TestPayloadConflict(t *testing.T) {
	key := wasteflake.Key{
		Repo: "synthetic/sample", HeadSHA: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		Runner: "go", RunID: "42", RunAttemptID: "1", TestID: "TestRepeated", TestAttempt: 1,
	}
	clean := key
	clean.TestID = "TestClean"

	const (
		first  = "2026-01-01T00:00:00Z"
		second = "2026-01-01T00:00:01Z"
	)
	// Allocate fresh duration and coverage storage for every delivery.
	event := func(k wasteflake.Key, ms int64, path, at string) wasteflake.Observation {
		return wasteflake.Observation{
			Key: k, Result: "pass", DurationMS: &ms, Coverage: []string{path}, ObservedAt: at,
		}
	}
	for _, tc := range []struct {
		name, path, at string
	}{
		{"coverage", "b.go", first},
		{"observed_at", "a.go", second},
		{"control", "a.go", first},
	} {
		for _, order := range []string{"ABAB", "BBAA"} {
			t.Run(tc.name+"/"+order, func(t *testing.T) {
				a := func() wasteflake.Observation { return event(key, 11, "a.go", first) }
				b := func() wasteflake.Observation { return event(key, 11, tc.path, tc.at) }
				c := func() wasteflake.Observation { return event(clean, 37, "clean.go", first) }
				var events []wasteflake.Observation
				for _, id := range order {
					if id == 'A' {
						events = append(events, a())
					} else {
						events = append(events, b())
					}
				}
				got := wasteflake.Attribute(append(events, c()), map[wasteflake.Key]string{
					key: "flaky", clean: "flaky",
				})

				want := []wasteflake.Observation{a(), b()}
				redeliveries, total, incomplete := 2, int64(37), true
				if tc.name == "control" {
					want = want[:1]
					redeliveries, total, incomplete = 3, 48, false
				}
				if len(got.Entries) != 2 || len(got.MissingIdentity) != 0 {
					t.Fatalf("unexpected identities: %+v", got)
				}
				if !reflect.DeepEqual(got.Entries[clean], &wasteflake.Entry{Observations: []wasteflake.Observation{c()}}) {
					t.Errorf("unexpected clean entry: %+v", got.Entries[clean])
				}
				entry := got.Entries[key]
				if entry == nil || len(entry.Observations) != len(want) || entry.Redeliveries != redeliveries {
					t.Fatalf("entry = %+v, want %d variants and %d redeliveries", entry, len(want), redeliveries)
				}
				// Compare both retained payloads without requiring a particular order.
				if len(want) == 2 && reflect.DeepEqual(entry.Observations[0], want[1]) {
					want[0], want[1] = want[1], want[0]
				}
				if !reflect.DeepEqual(entry.Observations, want) {
					t.Errorf("retained %v, want %v", entry.Observations, want)
				}
				if got.KnownFlakyMS == nil {
					t.Fatalf("missing known subtotal, want %d ms", total)
				}
				if *got.KnownFlakyMS != total || got.Incomplete != incomplete {
					t.Errorf("got %d ms, incomplete=%t, want %d ms, incomplete=%t",
						*got.KnownFlakyMS, got.Incomplete, total, incomplete)
				}
			})
		}
	}
}

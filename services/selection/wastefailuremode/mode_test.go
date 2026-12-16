// Offline acceptance oracle for mode evidence. Only attribution uses production code.
// From services/selection: go test -count=1 -v ./wastefailuremode -run '^TestFailureMode$'
package wastefailuremode_test

import (
	"reflect"
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/wasteflake"
)

func TestFailureMode(t *testing.T) {
	// One synthetic job, one command (go test ./cart), one fixed retry sequence.
	key := wasteflake.Key{Repo: "example/shop", HeadSHA: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", Runner: "go", RunID: "42", RunAttemptID: "1", TestID: "cart.TestTotal"}
	event := func(attempt int, result, at string, ms int64) wasteflake.Observation {
		k := key
		k.TestAttempt = attempt
		return wasteflake.Observation{Key: k, Result: result, ObservedAt: at, DurationMS: &ms}
	}
	events := []wasteflake.Observation{
		event(1, "failed", "2026-01-01T00:00:04Z", 4000),
		event(2, "failed", "2026-01-01T00:00:11Z", 7000),
		event(3, "passed", "2026-01-01T00:00:12Z", 1000),
	}
	// Synthetic diagnostics identify two distinct failures. Independent triage
	// covers only the timeout. Neither the wrong total nor the pass inherits it.
	modes := map[wasteflake.Key]string{events[0].Key: "timeout", events[1].Key: "wrong total"}
	type finding struct{ mode, verdict string }
	for _, tc := range []struct {
		name   string
		triage []finding
		wantMS int64 // -1 means unknown, never a measured zero
	}{
		{"timeout only", []finding{{"timeout", "flaky"}}, 4000},
		{"missing", nil, -1},
		{"conflicting", []finding{{"timeout", "flaky"}, {"timeout", "non_flaky"}}, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Bind only unanimous independent evidence to an occurrence.
			classes := make(map[wasteflake.Key]string)
			for k, mode := range modes {
				for _, f := range tc.triage {
					if f.mode != mode {
						continue
					}
					if prior, ok := classes[k]; ok && prior != f.verdict {
						delete(classes, k)
						break
					}
					classes[k] = f.verdict
				}
			}
			got := wasteflake.Attribute(events, classes)
			if !got.Incomplete || len(got.Entries) != len(events) {
				t.Fatalf("want incomplete report with all three observations, got %+v", got)
			}
			for _, ev := range events {
				entry := got.Entries[ev.Key]
				if entry == nil || entry.Redeliveries != 0 || !reflect.DeepEqual(entry.Observations, []wasteflake.Observation{ev}) {
					t.Fatalf("attempt %d: got %+v, want %+v", ev.TestAttempt, entry, ev)
				}
			}
			if tc.wantMS < 0 {
				if got.KnownFlakyMS != nil {
					t.Fatalf("got %d ms, want unknown", *got.KnownFlakyMS)
				}
				return
			}
			if got.KnownFlakyMS == nil {
				t.Fatal("missing known flaky subtotal")
			}
			if *got.KnownFlakyMS != tc.wantMS {
				t.Fatalf("got %d ms, want %d", *got.KnownFlakyMS, tc.wantMS)
			}
		})
	}
}

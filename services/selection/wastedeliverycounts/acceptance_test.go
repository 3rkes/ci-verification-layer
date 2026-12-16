// From services/selection: go test -count=1 -v ./wastedeliverycounts -run '^TestDeliveryCounts$'
package wastedeliverycounts_test

import (
	"reflect"
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/wasteflake"
)

func TestDeliveryCounts(t *testing.T) {
	a := wasteflake.Key{
		Repo: "synthetic/deliveries", HeadSHA: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		Runner: "pytest", RunID: "run1", RunAttemptID: "attempt1", TestID: "A", TestAttempt: 1,
	}
	b, c := a, a
	b.TestID, c.TestID = "B", "C"
	observation := func(k wasteflake.Key) wasteflake.Observation {
		ms := int64(13)
		return wasteflake.Observation{
			Key: k, Result: "failed", ObservedAt: "2026-01-01T00:00:01Z",
			DurationMS: &ms, Coverage: []string{"src/example.py"},
		}
	}

	for _, tc := range []struct {
		name                    string
		order                   []wasteflake.Key
		wantA, wantB, wantTotal int
	}{
		{"grouped", []wasteflake.Key{a, a, a, a, a, b, b, b, c}, 4, 2, 6},
		{"interleaved", []wasteflake.Key{a, b, a, c, a, b, a, b, a}, 4, 2, 6},
		{"reverse", []wasteflake.Key{c, b, b, b, a, a, a, a, a}, 4, 2, 6},
		{"single", []wasteflake.Key{a, b, c}, 0, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var rows []wasteflake.Observation
			for _, k := range tc.order {
				rows = append(rows, observation(k))
			}
			report := wasteflake.Attribute(rows, map[wasteflake.Key]string{a: "flaky", b: "non_flaky", c: "flaky"})
			if report.Incomplete || len(report.MissingIdentity) != 0 || len(report.Entries) != 3 || report.KnownFlakyMS == nil {
				t.Fatalf("want complete evidence for three keys and a subtotal, got %+v", report)
			}
			if got := *report.KnownFlakyMS; got != 26 {
				t.Errorf("flaky subtotal = %d ms, want 26", got)
			}

			retained, redelivered := 0, 0
			for k, want := range map[wasteflake.Key]int{a: tc.wantA, b: tc.wantB, c: 0} {
				entry := report.Entries[k]
				if entry == nil || len(entry.Observations) != 1 || !reflect.DeepEqual(entry.Observations[0], observation(k)) {
					t.Fatalf("%s: want one unchanged observation, got %+v", k.TestID, entry)
				}
				if entry.Redeliveries != want {
					t.Errorf("%s: redeliveries = %d, want %d", k.TestID, entry.Redeliveries, want)
				}
				retained += len(entry.Observations)
				redelivered += entry.Redeliveries
			}
			if retained != 3 || redelivered != tc.wantTotal || retained+redelivered != len(rows) {
				t.Errorf("%d rows: retained %d, redelivered %d; want 3 and %d", len(rows), retained, redelivered, tc.wantTotal)
			}
		})
	}
}

// From services/selection:
// go test -count=1 -v ./wastekeyholes -run '^TestOccurrenceKeyHoles$'
package wastekeyholes_test

import (
	"reflect"
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/wasteflake"
)

func TestOccurrenceKeyHoles(t *testing.T) {
	key := wasteflake.Key{
		Repo: "synthetic/example", HeadSHA: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		Runner: "pytest", RunID: "42", RunAttemptID: "1", TestID: "test_example.py::test_one", TestAttempt: 1,
	}
	row := func(k wasteflake.Key, ms int64) wasteflake.Observation {
		return wasteflake.Observation{Key: k, Result: "failed", ObservedAt: "2026-01-01T00:00:00Z", DurationMS: &ms}
	}

	for _, tc := range []struct {
		name   string
		damage func(*wasteflake.Key)
	}{
		{"Repo", func(k *wasteflake.Key) { k.Repo = "" }},
		{"HeadSHA", func(k *wasteflake.Key) { k.HeadSHA = "" }},
		{"Runner", func(k *wasteflake.Key) { k.Runner = "" }},
		{"RunID", func(k *wasteflake.Key) { k.RunID = "" }},
		{"RunAttemptID", func(k *wasteflake.Key) { k.RunAttemptID = "" }},
		{"TestID", func(k *wasteflake.Key) { k.TestID = "" }},
		{"zero TestAttempt", func(k *wasteflake.Key) { k.TestAttempt = 0 }},
		{"negative TestAttempt", func(k *wasteflake.Key) { k.TestAttempt = -1 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			broken := key
			tc.damage(&broken)
			good, bad := row(key, 19), row(broken, 71)
			for _, order := range []struct {
				name   string
				events []wasteflake.Observation
			}{
				{"intact first", []wasteflake.Observation{good, bad}},
				{"damaged first", []wasteflake.Observation{bad, good}},
				{"damaged only", []wasteflake.Observation{bad}},
			} {
				t.Run(order.name, func(t *testing.T) {
					wantEntries := map[wasteflake.Key]*wasteflake.Entry{}
					mixed := len(order.events) == 2
					if mixed {
						wantEntries[key] = &wasteflake.Entry{Observations: []wasteflake.Observation{row(key, 19)}}
					}
					wantMissing := []wasteflake.Observation{row(broken, 71)}
					got := wasteflake.Attribute(order.events, map[wasteflake.Key]string{key: "flaky", broken: "flaky"})
					if !got.Incomplete {
						t.Error("expected incomplete report")
					}
					if !reflect.DeepEqual(got.MissingIdentity, wantMissing) {
						t.Errorf("MissingIdentity = %+v, want %+v", got.MissingIdentity, wantMissing)
					}
					if !reflect.DeepEqual(got.Entries, wantEntries) {
						t.Errorf("Entries = %v, want %v", got.Entries, wantEntries)
					}
					switch {
					case mixed && got.KnownFlakyMS == nil:
						t.Error("missing 19 ms subtotal")
					case !mixed && got.KnownFlakyMS != nil:
						t.Errorf("subtotal = %d ms, want nil", *got.KnownFlakyMS)
					case mixed && *got.KnownFlakyMS != 19:
						t.Errorf("subtotal = %d ms, want 19", *got.KnownFlakyMS)
					}
				})
			}
		})
	}
}

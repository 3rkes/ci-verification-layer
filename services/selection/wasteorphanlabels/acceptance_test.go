// From services/selection: go test -count=1 -v ./wasteorphanlabels -run '^TestOrphanLabels$'
package wasteorphanlabels_test

import (
	"reflect"
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/wasteflake"
)

func TestOrphanLabels(t *testing.T) {
	key := wasteflake.Key{
		Repo: "example/shop", HeadSHA: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		Runner: "go", RunID: "42", RunAttemptID: "1", TestID: "cart.TestTotal", TestAttempt: 1,
	}
	// Only the classification key varies. The observation belongs to one job.
	observation := func() wasteflake.Observation {
		ms := int64(41)
		return wasteflake.Observation{
			Key: key, Result: "failed", ObservedAt: "2026-01-01T00:00:01Z", DurationMS: &ms,
		}
	}

	for _, field := range []struct {
		name   string
		change func(*wasteflake.Key)
	}{
		{"Repo", func(k *wasteflake.Key) { k.Repo = "example/store" }},
		{"HeadSHA", func(k *wasteflake.Key) { k.HeadSHA = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb" }},
		{"Runner", func(k *wasteflake.Key) { k.Runner = "pytest" }},
		{"RunID", func(k *wasteflake.Key) { k.RunID = "43" }},
		{"RunAttemptID", func(k *wasteflake.Key) { k.RunAttemptID = "2" }},
		{"TestID", func(k *wasteflake.Key) { k.TestID = "cart.TestTax" }},
		{"TestAttempt", func(k *wasteflake.Key) { k.TestAttempt = 2 }},
	} {
		orphan := key
		field.change(&orphan)
		total := int64(41)
		for _, tc := range []struct {
			name, exact string
			incomplete  bool
			subtotal    *int64
		}{
			{"orphan_only", "", true, nil},
			{"exact_non_flaky", "non_flaky", false, nil},
			{"exact_flaky", "flaky", false, &total},
		} {
			t.Run(field.name+"/"+tc.name, func(t *testing.T) {
				labels := map[wasteflake.Key]string{orphan: "flaky"}
				if tc.exact != "" {
					labels[key] = tc.exact
				}
				got := wasteflake.Attribute([]wasteflake.Observation{observation()}, labels)
				want := &wasteflake.Entry{Observations: []wasteflake.Observation{observation()}}
				if len(got.Entries) != 1 || !reflect.DeepEqual(got.Entries[key], want) {
					t.Errorf("entries = %v, original entry = %+v, want only %+v", got.Entries, got.Entries[key], want)
				}
				if len(got.MissingIdentity) != 0 || got.Incomplete != tc.incomplete {
					t.Errorf("missing = %v, incomplete = %t, want no missing identity and incomplete = %t", got.MissingIdentity, got.Incomplete, tc.incomplete)
				}
				if !reflect.DeepEqual(got.KnownFlakyMS, tc.subtotal) {
					t.Errorf("unexpected flaky subtotal for exact label %q", tc.exact)
				}
			})
		}
	}
}

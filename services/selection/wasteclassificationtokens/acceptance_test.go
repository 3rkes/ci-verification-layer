// From services/selection: go test -count=1 -v ./wasteclassificationtokens -run '^TestClassificationTokens$'
package wasteclassificationtokens_test

import (
	"reflect"
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/wasteflake"
)

func TestClassificationTokens(t *testing.T) {
	control := wasteflake.Key{
		Repo: "synthetic/tokens", HeadSHA: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		Runner: "pytest", RunID: "run1", RunAttemptID: "attempt1",
		TestID: "test_control", TestAttempt: 1,
	}
	row := control
	row.TestID = "test_row"
	measured := func(key wasteflake.Key, ms int64) wasteflake.Observation {
		return wasteflake.Observation{
			Key: key, Result: "passed", DurationMS: &ms, ObservedAt: "2026-01-01T00:00:00Z",
		}
	}

	for _, tc := range []struct {
		name, token          string
		omit, wantIncomplete bool
		wantMS               int64
	}{
		{"blank", "", false, true, 17},
		{"uppercase", "FLAKY", false, true, 17},
		{"trailing_space", "flaky ", false, true, 17},
		{"leading_space", " non_flaky", false, true, 17},
		{"unknown", "unknown", false, true, 17},
		{"omitted", "", true, true, 17},
		{"exact_non_flaky", "non_flaky", false, false, 17},
		{"exact_flaky", "flaky", false, false, 60},
	} {
		t.Run(tc.name, func(t *testing.T) {
			classes := map[wasteflake.Key]string{control: "flaky"}
			if !tc.omit {
				classes[row] = tc.token
			}
			got := wasteflake.Attribute([]wasteflake.Observation{measured(control, 17), measured(row, 43)}, classes)
			if got.Incomplete != tc.wantIncomplete || len(got.MissingIdentity) != 0 || len(got.Entries) != 2 {
				t.Errorf("want incomplete=%t, two entries and no missing identities, got %+v", tc.wantIncomplete, got)
			}
			for _, want := range []wasteflake.Observation{measured(control, 17), measured(row, 43)} {
				entry := got.Entries[want.Key]
				if entry == nil || entry.Redeliveries != 0 || !reflect.DeepEqual(entry.Observations, []wasteflake.Observation{want}) {
					t.Errorf("%s: want one unchanged observation and no redeliveries, got %+v", want.TestID, entry)
				}
			}
			if got.KnownFlakyMS == nil {
				t.Fatalf("missing flaky subtotal, want %d ms", tc.wantMS)
			}
			if *got.KnownFlakyMS != tc.wantMS {
				t.Errorf("flaky subtotal = %d ms, want %d", *got.KnownFlakyMS, tc.wantMS)
			}
		})
	}
}

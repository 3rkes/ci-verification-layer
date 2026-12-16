// From services/selection: go test -count=1 -v ./wasteflakyzero -run '^TestFlakyZero$'
package wasteflakyzero_test

import (
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/wasteflake"
)

func TestFlakyZero(t *testing.T) {
	stableMS, zeroMS := int64(27), int64(0)
	stable := wasteflake.Observation{
		Key: wasteflake.Key{
			Repo: "synthetic/example", HeadSHA: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			Runner: "go", RunID: "1", RunAttemptID: "1", TestID: "TestStable", TestAttempt: 1,
		},
		Result: "pass", ObservedAt: "2026-01-01T00:00:00Z", DurationMS: &stableMS,
	}
	measured := stable
	measured.TestID = "TestFlaky"
	measured.DurationMS = &zeroMS
	missing := measured
	missing.DurationMS = nil
	classes := map[wasteflake.Key]string{stable.Key: "non_flaky", measured.Key: "flaky"}

	for _, tc := range []struct {
		name           string
		events         []wasteflake.Observation
		wantEntries    int
		wantZero       bool
		wantIncomplete bool
	}{
		{"measured zero", []wasteflake.Observation{stable, measured}, 2, true, false},
		{"missing duration", []wasteflake.Observation{stable, missing}, 2, false, true},
		{"non-flaky only", []wasteflake.Observation{stable}, 1, false, false},
		{"empty ledger", nil, 0, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := wasteflake.Attribute(tc.events, classes)
			if n := len(got.Entries); n != tc.wantEntries {
				t.Errorf("entries = %d, want %d", n, tc.wantEntries)
			}
			if got.Incomplete != tc.wantIncomplete {
				t.Errorf("Incomplete = %t, want %t", got.Incomplete, tc.wantIncomplete)
			}
			if tc.wantZero {
				if got.KnownFlakyMS == nil {
					t.Error("KnownFlakyMS = nil, want measured zero")
				} else if *got.KnownFlakyMS != 0 {
					t.Errorf("KnownFlakyMS = %d, want 0", *got.KnownFlakyMS)
				}
			} else if got.KnownFlakyMS != nil {
				t.Errorf("KnownFlakyMS = %d, want nil", *got.KnownFlakyMS)
			}
		})
	}
}

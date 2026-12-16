// From services/selection:
// go test -count=1 -v ./wastecoveragepresence -run '^TestCoveragePresence$'
package wastecoveragepresence_test

import (
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/wasteflake"
)

func TestCoveragePresence(t *testing.T) {
	key := wasteflake.Key{
		Repo: "synthetic/example", HeadSHA: "0123456789abcdef0123456789abcdef01234567",
		Runner: "go", RunID: "1", RunAttemptID: "1", TestID: "TestExample", TestAttempt: 1,
	}
	classifications := map[wasteflake.Key]string{key: "flaky"}
	ms := int64(23)
	unmeasured := wasteflake.Observation{
		Key: key, Result: "failed", ObservedAt: "2026-01-01T00:00:00Z", DurationMS: &ms,
	}
	empty := unmeasured
	empty.Coverage = []string{}

	for _, tc := range []struct {
		name             string
		first, second    wasteflake.Observation
		wantNil, wantSet int
	}{
		{"unmeasured", unmeasured, unmeasured, 1, 0},
		{"measured empty", empty, empty, 0, 1},
		{"conflict", unmeasured, empty, 1, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			report := wasteflake.Attribute([]wasteflake.Observation{tc.first, tc.second}, classifications)
			entry := report.Entries[key]
			if entry == nil || len(report.Entries) != 1 || len(report.MissingIdentity) != 0 {
				t.Fatalf("expected one identified occurrence, got %+v", report)
			}
			var absent, measured int
			for _, obs := range entry.Observations {
				switch {
				case obs.Coverage == nil:
					absent++
				case len(obs.Coverage) == 0:
					measured++
				default:
					t.Fatalf("unexpected covered paths %v", obs.Coverage)
				}
			}
			if absent != tc.wantNil || measured != tc.wantSet {
				t.Errorf("retained (absent, empty) = (%d, %d), want (%d, %d)", absent, measured, tc.wantNil, tc.wantSet)
			}
			if tc.wantNil == 1 && tc.wantSet == 1 {
				if entry.Redeliveries != 0 || !report.Incomplete || report.KnownFlakyMS != nil {
					t.Errorf("want zero repeats, incomplete evidence and nil subtotal, got %+v, %+v", entry, report)
				}
				return
			}
			if entry.Redeliveries != 1 || report.Incomplete || report.KnownFlakyMS == nil || *report.KnownFlakyMS != 23 {
				t.Errorf("want one repeat and complete 23 ms subtotal, got %+v, %+v", entry, report)
			}
		})
	}
}

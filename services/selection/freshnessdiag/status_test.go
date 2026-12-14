package freshnessdiag_test

import (
	"testing"
	"time"

	"github.com/3rkes/ci-verification-layer/services/selection/freshnessdiag"
)

func TestCoverageFreshnessDiagnostics(t *testing.T) {
	now := time.Date(2030, 1, 2, 12, 0, 0, 0, time.UTC)
	limit := time.Minute
	future := now.Add(time.Nanosecond)
	expiry := now.Add(-limit)
	inside := expiry.Add(time.Nanosecond)
	older := expiry.Add(-time.Nanosecond)
	var unknown time.Time

	for _, tc := range []struct {
		name            string
		clock, evidence *time.Time
		limit           time.Duration
		want            string
	}{
		{"missing_clock", nil, &now, limit, "unavailable"},
		{"missing_evidence", &now, nil, limit, "unavailable"},
		{"zero_clock", &unknown, &now, limit, "unavailable"},
		{"zero_evidence", &now, &unknown, limit, "unavailable"},
		{"zero_limit", &now, &now, 0, "unavailable"},
		{"negative_limit", &now, &now, -limit, "unavailable"},
		{"future", &now, &future, limit, "future"},
		{"at_clock", &now, &now, limit, "usable"},
		{"just_inside", &now, &inside, limit, "usable"},
		{"exact_expiry", &now, &expiry, limit, "expired"},
		{"past_expiry", &now, &older, limit, "expired"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Match the entire public diagnostic, including absence of identifiers.
			if got := freshnessdiag.Project(tc.clock, tc.evidence, tc.limit); string(got) != tc.want {
				t.Fatalf("diagnostic = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFreshnessAcrossLocalMidnight(t *testing.T) {
	offset := time.FixedZone("synthetic", 2*60*60)
	clock := time.Date(2030, 1, 2, 0, 0, 30, 0, offset)
	limit := time.Minute

	for _, tc := range []struct {
		name string
		age  time.Duration
		want string
	}{
		{"equal_instant", 0, "usable"},
		{"just_inside_expiry", limit - time.Nanosecond, "usable"},
		{"exact_expiry", limit, "expired"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			localEvidence := clock.Add(-tc.age)
			utcEvidence := localEvidence.UTC()
			utcClock := clock.UTC()
			if string(freshnessdiag.Project(&clock, &utcEvidence, limit)) != tc.want ||
				string(freshnessdiag.Project(&utcClock, &localEvidence, limit)) != tc.want {
				t.Errorf("both zone representations must report exactly %q", tc.want)
			}
		})
	}
}

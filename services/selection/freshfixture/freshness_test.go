package freshfixture

import (
	"testing"
	"time"
)

// usableCoverage models only the freshness prerequisite for coverage.
// Missing or invalid inputs require fallback. At the caller's limit the
// evidence is already stale. A true result cannot authorize skipping a test.
func usableCoverage(now, lastFullRun *time.Time, limit time.Duration) bool {
	if now == nil || lastFullRun == nil || now.IsZero() || lastFullRun.IsZero() || limit <= 0 {
		return false
	}
	age := now.Sub(*lastFullRun)
	return age >= 0 && age < limit
}

func TestLastFullRunFreshness(t *testing.T) {
	now := time.Date(2030, time.January, 2, 12, 0, 0, 0, time.UTC)
	limit := 10 * time.Minute
	recent := now.Add(-2 * time.Minute)
	justInside := now.Add(-limit + time.Nanosecond)
	boundary := now.Add(-limit)
	older := boundary.Add(-time.Nanosecond)
	future := now.Add(time.Nanosecond)
	var unknown time.Time

	for _, tc := range []struct {
		name            string
		clock, evidence *time.Time
		limit           time.Duration
		want            bool
	}{
		{"missing_clock", nil, &recent, limit, false},
		{"missing_evidence", &now, nil, limit, false},
		{"zero_clock", &unknown, &recent, limit, false},
		{"unknown_evidence", &now, &unknown, limit, false},
		{"future", &now, &future, limit, false},
		{"at_clock", &now, &now, limit, true},
		{"clearly_fresh", &now, &recent, limit, true},
		{"just_inside_limit", &now, &justInside, limit, true},
		{"exact_stale_boundary", &now, &boundary, limit, false},
		{"past_limit", &now, &older, limit, false},
		{"shorter_caller_limit", &now, &recent, time.Minute, false},
		{"zero_limit", &now, &now, 0, false},
		{"negative_limit", &now, &now, -time.Second, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := usableCoverage(tc.clock, tc.evidence, tc.limit); got != tc.want {
				t.Errorf("usableCoverage(%v, %v, %v) = %t, want %t", tc.clock, tc.evidence, tc.limit, got, tc.want)
			}
		})
	}
}

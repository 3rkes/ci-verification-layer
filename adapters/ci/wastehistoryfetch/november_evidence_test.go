// synthetic November fixture for #1728. No reader wire, real runs or billing data.
package wastehistoryfetch_test

import (
	"maps"
	"testing"
	"time"
)

type novemberKey struct{ repository, run, attempt, job string }
type novemberScope struct {
	invocation, repository string
	from, until            time.Time
}
type novemberMember struct {
	key   novemberKey
	start time.Time
}
type novemberRow struct {
	key     novemberKey
	seconds *int64 // exact whole seconds at one-second resolution
	class   string
}
type novemberLabel struct {
	key    novemberKey
	status string
}
type novemberTraversal struct {
	scope  novemberScope
	roster []novemberMember
	status string
}
type novemberFixture struct {
	candidate struct {
		scope novemberScope
		rows  []novemberRow
	}
	traversal *novemberTraversal
	pricing   struct {
		scope  novemberScope
		labels []novemberLabel
	}
}

func novemberUTC(month time.Month, day int) time.Time {
	return time.Date(2026, month, day, 0, 0, 0, 0, time.UTC)
}

// Pin membership and classifications before constructing any observations.
func novemberExpectation() (novemberScope, map[novemberMember]string) {
	start := novemberUTC(time.November, 2)
	return novemberScope{"november", "r", novemberUTC(time.November, 1), novemberUTC(time.December, 1)}, map[novemberMember]string{
		{novemberKey{"r", "old", "first", "build"}, start}:    "original",
		{novemberKey{"r", "old", "second", "build"}, start}:   "retry",
		{novemberKey{"r", "old", "first", "missing"}, start}:  "original",
		{novemberKey{"r", "old", "first", "reversed"}, start}: "original",
	}
}

func syntheticNovember() novemberFixture {
	var f novemberFixture
	scope := novemberScope{"november", "r", novemberUTC(time.November, 1), novemberUTC(time.December, 1)}
	f.candidate.scope = scope
	original, retrySeconds := int64(61), int64(2)
	f.candidate.rows = []novemberRow{
		{novemberKey{"r", "old", "first", "build"}, &original, "original"},
		{novemberKey{"r", "old", "second", "build"}, &retrySeconds, "retry"},
		{novemberKey{"r", "old", "first", "missing"}, nil, "original"},
		{novemberKey{"r", "old", "first", "reversed"}, nil, "original"},
	}
	start := novemberUTC(time.November, 2)
	f.traversal = &novemberTraversal{scope, []novemberMember{
		{novemberKey{"r", "old", "first", "build"}, start},
		{novemberKey{"r", "old", "second", "build"}, start},
		{novemberKey{"r", "old", "first", "missing"}, start},
		{novemberKey{"r", "old", "first", "reversed"}, start},
	}, "partial"}
	f.pricing.scope = scope
	f.pricing.labels = []novemberLabel{
		{novemberKey{"r", "old", "first", "build"}, "unpriced"},
		{novemberKey{"r", "old", "second", "build"}, "unpriced"},
		{novemberKey{"r", "old", "first", "missing"}, "unpriced"},
		{novemberKey{"r", "old", "first", "reversed"}, "unpriced"},
	}
	return f
}

// Each proof must independently cover the trusted roster exactly once.
func (f novemberFixture) partial(scope novemberScope, expected map[novemberMember]string) bool {
	p := f.traversal
	if p == nil || p.scope != scope || p.status != "partial" {
		return false
	}
	remaining := maps.Clone(expected)
	for _, member := range p.roster {
		if _, ok := remaining[member]; !ok {
			return false
		}
		delete(remaining, member)
	}
	return len(remaining) == 0
}

func (f novemberFixture) allUnpriced(scope novemberScope, expected map[novemberMember]string) bool {
	if f.pricing.scope != scope {
		return false
	}
	remaining := make(map[novemberKey]bool)
	for member := range expected {
		remaining[member.key] = true
	}
	for _, label := range f.pricing.labels {
		if !remaining[label.key] || label.status != "unpriced" {
			return false
		}
		delete(remaining, label.key)
	}
	return len(remaining) == 0
}

func TestSyntheticNovemberEvidence(t *testing.T) {
	scope, expected := novemberExpectation()
	for _, tc := range []struct {
		name                      string
		change                    func(*novemberFixture)
		wantPartial, wantUnpriced bool // false means unknown for that claim
	}{
		{"match", func(*novemberFixture) {}, true, true},
		{"missingTraversal", func(f *novemberFixture) { f.traversal = nil }, false, true},
		{"unknownTraversal", func(f *novemberFixture) { f.traversal.status = "unknown" }, false, true},
		{"unadmittedComplete", func(f *novemberFixture) { f.traversal.status = "complete" }, false, true},
		{"otherInvocation", func(f *novemberFixture) { f.traversal.scope.invocation = "other" }, false, true},
		{"otherRepository", func(f *novemberFixture) { f.traversal.scope.repository = "other" }, false, true},
		{"shiftFrom", func(f *novemberFixture) { f.traversal.scope.from = novemberUTC(time.November, 2) }, false, true},
		{"shiftUntil", func(f *novemberFixture) { f.traversal.scope.until = novemberUTC(time.December, 2) }, false, true},
		{"wrongStart", func(f *novemberFixture) { f.traversal.roster[2].start = novemberUTC(time.November, 3) }, false, true},
		{"missingStart", func(f *novemberFixture) { f.traversal.roster[2].start = time.Time{} }, false, true},
		{"shortRoster", func(f *novemberFixture) { f.traversal.roster = f.traversal.roster[:3] }, false, true},
		{"foreignMember", func(f *novemberFixture) { f.traversal.roster[3].key.run = "other" }, false, true},
		{"duplicateMember", func(f *novemberFixture) { f.traversal.roster[3] = f.traversal.roster[2] }, false, true},
		{"otherPricingInvocation", func(f *novemberFixture) { f.pricing.scope.invocation = "other" }, true, false},
		{"otherPricingWindow", func(f *novemberFixture) { f.pricing.scope.until = novemberUTC(time.December, 2) }, true, false},
		{"absentLabel", func(f *novemberFixture) { f.pricing.labels = f.pricing.labels[:3] }, true, false},
		{"unknownLabel", func(f *novemberFixture) { f.pricing.labels[2].status = "unknown" }, true, false},
		{"foreignLabel", func(f *novemberFixture) { f.pricing.labels[3].key.attempt = "second" }, true, false},
		{"duplicateLabel", func(f *novemberFixture) { f.pricing.labels[3] = f.pricing.labels[2] }, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := syntheticNovember()
			tc.change(&f)
			if f.candidate.scope != scope || len(expected) != 4 {
				t.Fatal("wrong November scope or roster")
			}
			remaining := make(map[novemberKey]string)
			for member, class := range expected {
				if member.key.repository != scope.repository || member.start.Location() != time.UTC || member.start.Before(scope.from) || !member.start.Before(scope.until) {
					t.Fatal("unresolved membership", member)
				}
				remaining[member.key] = class
			}
			var observed, retried int64
			timed := 0
			for _, row := range f.candidate.rows {
				class, ok := remaining[row.key]
				if !ok || row.class != class {
					t.Fatal("unexpected or repeated observation", row.key)
				}
				delete(remaining, row.key)
				if row.key.job != "build" {
					if row.seconds != nil {
						t.Fatal("expected untimed", row.key)
					}
					continue
				}
				if row.seconds == nil {
					t.Fatal("missing build time", row.key)
				}
				timed++
				observed += *row.seconds
				if class == "retry" {
					retried += *row.seconds
				}
			}
			if len(remaining) != 0 || timed != 2 || observed != 63 || retried != 2 {
				t.Fatalf("remaining %v, timed %d, observed %d s including %d s retry", remaining, timed, observed, retried)
			}
			if got := f.partial(scope, expected); got != tc.wantPartial {
				t.Errorf("partial traversal supported = %t", got)
			}
			if got := f.allUnpriced(scope, expected); got != tc.wantUnpriced {
				t.Errorf("0/4 priced supported = %t", got)
			}
			// Neither proof supplies full-window duration or actual billing.
		})
	}
}

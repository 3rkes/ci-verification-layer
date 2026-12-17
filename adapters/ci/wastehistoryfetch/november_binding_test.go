// Synthetic November controls only. Neither full duration nor billing is known.
package wastehistoryfetch_test

import (
	"slices"
	"testing"
	"time"
)

// Nil timing and false proof flags mean withheld, including for synthetic 0/4 priced.
func (f novemberFixture) novemberClaims() (observed, retry *int64, timed int, partial, unpriced bool) {
	scope, expected := novemberExpectation()
	if f.candidate.scope != scope || len(f.candidate.rows) != len(expected) {
		return
	}
	remaining := make(map[novemberKey]string)
	for member, class := range expected {
		remaining[member.key] = class
	}
	classesMatch := true
	for _, row := range f.candidate.rows {
		class, ok := remaining[row.key]
		if !ok {
			return
		}
		delete(remaining, row.key)
		if row.class != class {
			classesMatch = false
		}
		// Check exact fixture seconds before summing. Both non-build jobs stay untimed.
		if row.key.job != "build" {
			if row.seconds != nil {
				return
			}
			continue
		}
		want := int64(61)
		if class == "retry" {
			want = 2
		}
		if row.seconds == nil || *row.seconds != want {
			return
		}
	}

	var total, retried int64
	for _, row := range f.candidate.rows {
		if row.seconds != nil {
			timed++
			total += *row.seconds
			if row.class == "retry" {
				retried += *row.seconds
			}
		}
	}
	if classesMatch {
		retry = &retried
	}
	return &total, retry, timed, f.partial(scope, expected), f.allUnpriced(scope, expected)
}

func TestNovemberCandidateBinding(t *testing.T) {
	scope, expected := novemberExpectation()
	for _, tc := range []struct {
		name   string
		change func(*novemberFixture)
	}{
		{"staleInvocation", func(f *novemberFixture) { f.candidate.scope.invocation = "stale" }},
		{"repository", func(f *novemberFixture) { f.candidate.scope.repository = "other" }},
		{"from", func(f *novemberFixture) { f.candidate.scope.from = novemberUTC(time.November, 2) }},
		{"until", func(f *novemberFixture) { f.candidate.scope.until = novemberUTC(time.December, 2) }},
		{"missingUntimed", func(f *novemberFixture) { f.candidate.rows = f.candidate.rows[:3] }},
		{"duplicate", func(f *novemberFixture) { f.candidate.rows[3] = f.candidate.rows[2] }},
		{"substitution", func(f *novemberFixture) { f.candidate.rows[2].key.attempt = "second" }},
		{"timedMissing", func(f *novemberFixture) { f.candidate.rows[2].seconds = new(int64) }},
		{"timedReversed", func(f *novemberFixture) { f.candidate.rows[3].seconds = new(int64) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := syntheticNovember()
			tc.change(&f)
			observed, retry, timed, partial, unpriced := f.novemberClaims()
			if observed != nil || retry != nil || timed != 0 || partial || unpriced {
				t.Error("invalid candidate admitted a scoped claim")
			}
			if !f.partial(scope, expected) || !f.allUnpriced(scope, expected) {
				t.Fatal("candidate mutation invalidated a separate proof")
			}
		})
	}
	t.Run("reordered", func(t *testing.T) {
		f := syntheticNovember()
		slices.Reverse(f.candidate.rows)
		checkNovemberClaims(t, f, true, true, true)
	})
	t.Run("reclassifiedRetry", func(t *testing.T) {
		f := syntheticNovember()
		f.candidate.rows[1].class = "original"
		checkNovemberClaims(t, f, false, true, true)
	})
}

func checkNovemberClaims(t *testing.T, f novemberFixture, wantRetry, wantPartial, wantUnpriced bool) {
	t.Helper()
	observed, retry, timed, partial, unpriced := f.novemberClaims()
	if observed == nil || *observed != 63 || timed != 2 || len(f.candidate.rows) != 4 {
		t.Error("want 63 observed seconds and 2/4 timed")
	}
	if (retry != nil) != wantRetry || (retry != nil && *retry != 2) {
		t.Errorf("want 2 retry seconds supported = %t", wantRetry)
	}
	if partial != wantPartial || unpriced != wantUnpriced {
		t.Errorf("partial = %t, 0/4 priced = %t, want %t, %t", partial, unpriced, wantPartial, wantUnpriced)
	}
}

func TestNovemberIndependentProofs(t *testing.T) {
	type proofCase struct {
		name   string
		change func(*novemberFixture)
		valid  bool
	}
	match := proofCase{"match", func(*novemberFixture) {}, true}
	traversals := []proofCase{
		match,
		{"absent", func(f *novemberFixture) { f.traversal = nil }, false},
		{"stale", func(f *novemberFixture) { f.traversal.scope.invocation = "stale" }, false},
		{"changedStart", func(f *novemberFixture) { f.traversal.roster[2].start = novemberUTC(time.November, 3) }, false},
		{"unsupported", func(f *novemberFixture) { f.traversal.status = "complete" }, false},
	}
	labels := []proofCase{
		match,
		{"absent", func(f *novemberFixture) { f.pricing.labels = nil }, false},
		{"stale", func(f *novemberFixture) { f.pricing.scope.invocation = "stale" }, false},
		{"unsupported", func(f *novemberFixture) { f.pricing.labels[1].status = "unsupported" }, false},
		{"duplicate", func(f *novemberFixture) { f.pricing.labels[3] = f.pricing.labels[2] }, false},
		{"foreign", func(f *novemberFixture) { f.pricing.labels[2].key.repository = "other" }, false},
	}
	for _, traversal := range traversals {
		for _, pricing := range labels {
			t.Run("traversal_"+traversal.name+"/labels_"+pricing.name, func(t *testing.T) {
				f := syntheticNovember()
				traversal.change(&f)
				pricing.change(&f)
				checkNovemberClaims(t, f, true, traversal.valid, pricing.valid)
			})
		}
	}
}

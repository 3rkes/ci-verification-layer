package auditcoverage

import (
	"slices"
	"testing"
	"time"
)

func TestParentAndAttemptCoverage(t *testing.T) {
	start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)
	inWindow := func(at time.Time) bool { return !at.Before(start) && at.Before(end) }

	type parent struct {
		id       int
		created  time.Time
		attempts []time.Time
	}
	before := start.Add(-time.Hour)
	older := parent{1, before, []time.Time{before}}
	retried := parent{1, before, []time.Time{before, start.Add(time.Hour)}}
	current := parent{2, start, []time.Time{start}}
	later := parent{3, end, []time.Time{end}}

	// Only IDs are visible to the creation-window query. Count starts
	// independently in the synthetic history to witness what it misses.
	observe := func(history ...parent) ([]int, int) {
		var ids []int
		var starts int
		for _, p := range history {
			if inWindow(p.created) {
				ids = append(ids, p.id)
			}
			for _, at := range p.attempts {
				if inWindow(at) {
					starts++
				}
			}
		}
		return ids, starts
	}

	// A terminal page with no continuation exhausts only this query.
	// A nil count means unknown, including for an empty prefix.
	type counts struct{ parents, attempts *int }
	render := func(ids []int, terminal, hasNext bool) counts {
		if !terminal || hasNext {
			return counts{}
		}
		n := len(ids)
		return counts{parents: &n}
	}

	for _, tc := range []struct {
		name string
		want []int
	}{
		{"created_at_start", []int{2}},
		{"empty_created_roster", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			common := []parent{later}
			if len(tc.want) > 0 {
				common = append(common, current)
			}
			ids, starts := observe(append(common, older)...)
			retryIDs, retryStarts := observe(append(common, retried)...)
			if !slices.Equal(ids, tc.want) || !slices.Equal(ids, retryIDs) ||
				starts != len(tc.want) || retryStarts != starts+1 {
				t.Fatalf("without retry: %v, %d starts; with retry: %v, %d starts", ids, starts, retryIDs, retryStarts)
			}
			got := render(ids, true, false)
			if got.parents == nil || *got.parents != len(tc.want) || got.attempts != nil {
				t.Fatalf("want %d observed parents and unknown attempts", len(tc.want))
			}
		})
	}

	t.Run("truncated_empty_prefix", func(t *testing.T) {
		for _, got := range []counts{render(nil, false, true), render(nil, false, false), render(nil, true, true)} {
			if got != (counts{}) {
				t.Fatal("incomplete terminal evidence must leave both counts unknown")
			}
		}
	})
}

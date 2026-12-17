package projectionrostercheck

import (
	"math"
	"slices"
	"testing"
	"time"
)

func TestRosterSeconds(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	scope := Scope{"fixture", "capture", start, start.Add(30 * 24 * time.Hour)}
	other := scope
	other.Invocation = "other"

	a, b, c := job("build", 1), job("test", 1), job("lint", 1)
	pair := []Identity{a, b}
	measured := func(id Identity, seconds int64) Delivery {
		return Delivery{id, &seconds}
	}
	for _, tc := range []struct {
		name   string
		roster []Identity
		rows   []Delivery
		want   Summary
	}{
		{
			"cancellation", pair,
			[]Delivery{measured(a, 61), measured(b, -61)},
			Summary{Reason: InvalidDuration, Expected: 2, Observed: 2},
		},
		{
			"negative redelivery", pair,
			[]Delivery{measured(a, -1), measured(a, 1), measured(b, 61)},
			Summary{Reason: InvalidDuration, Expected: 2, Observed: 2},
		},
		{
			"negative extra", pair,
			[]Delivery{measured(a, 61), measured(c, -1)},
			Summary{Reason: InvalidDuration, Expected: 2, Observed: 2, Missing: 1, Extra: 1},
		},
		{
			"overflow", pair,
			[]Delivery{measured(a, math.MaxInt64), measured(b, 1)},
			Summary{Reason: InvalidDuration, Expected: 2, Observed: 2},
		},
		{
			"maximum with repeats zero and unknown", []Identity{a, b, c},
			[]Delivery{measured(a, math.MaxInt64), measured(a, math.MaxInt64), measured(b, 0), {c, nil}},
			Summary{Reason: Complete, Expected: 3, Observed: 3, Timed: 2, MeasuredSeconds: math.MaxInt64},
		},
		{
			"disputed maximum", pair,
			[]Delivery{measured(a, math.MaxInt64), measured(b, 61), measured(a, 1)},
			Summary{Reason: ConflictingTime, Expected: 2, Observed: 2, Timed: 1, MeasuredSeconds: 61},
		},
		{
			"ordinary mismatch", pair,
			[]Delivery{measured(a, 61), {c, nil}},
			Summary{Reason: RosterMismatch, Expected: 2, Observed: 2, Missing: 1, Extra: 1, Timed: 1, MeasuredSeconds: 61},
		},
		{"empty", nil, nil, Summary{Reason: Complete}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reversed := slices.Clone(tc.rows)
			slices.Reverse(reversed)
			for order, rows := range [][]Delivery{tc.rows, reversed} {
				if got := Check(tc.roster, rows); got != tc.want {
					t.Errorf("order %d Check = %+v, want %+v", order, got, tc.want)
				}
				if got, err := CheckScoped(scope, scope, tc.roster, rows); err != nil || got != tc.want {
					t.Errorf("order %d CheckScoped = %+v, %v, want %+v, nil", order, got, err, tc.want)
				}
				if got, err := CheckScoped(scope, other, tc.roster, rows); err != ErrScope || got != (Summary{}) {
					t.Errorf("order %d mismatched scope = %+v, %v, want zero summary and ErrScope", order, got, err)
				}
			}
		})
	}
}

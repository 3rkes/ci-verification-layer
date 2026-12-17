package wasteoverlap

import (
	"math"
	"reflect"
	"testing"
)

func TestSummarizeDistinctOverflow1427(t *testing.T) {
	span := func(id string, end int64) Delivery {
		return Delivery{id, Interval{ms(0), ms(end)}}
	}
	a := span("a", math.MaxInt64)
	b := span("b", math.MaxInt64)
	maxSeconds := float64(math.MaxInt64) / 1000

	t.Run("repeated_max_span_counts_once", func(t *testing.T) {
		got, conflicts, err := SummarizeDistinct([]Delivery{a, span("a", math.MaxInt64), a}, nil)
		want := Report{Assigned: 1, Unassigned: 0, KnownActiveSeconds: &maxSeconds, KnownOccupiedSeconds: &maxSeconds}
		if err != nil || conflicts != 0 || !reflect.DeepEqual(got, want) {
			t.Fatalf("report=%+v conflicts=%d err=%v, want one max span and no conflicts", got, conflicts, err)
		}
	})

	t.Run("distinct_max_spans_overflow", func(t *testing.T) {
		got, conflicts, err := SummarizeDistinct([]Delivery{a, b}, nil)
		if err == nil || conflicts != 0 || got != (Report{}) {
			t.Fatalf("report=%+v conflicts=%d err=%v, want error and zero results", got, conflicts, err)
		}
	})

	t.Run("conflict_preserves_clean_time", func(t *testing.T) {
		changed := span("a", 1)
		clean := span("clean", 2500)
		cleanSeconds := 2.5
		want := Report{Assigned: 1, Unassigned: 1, KnownActiveSeconds: &cleanSeconds, KnownOccupiedSeconds: &cleanSeconds}
		for _, rows := range [][]Delivery{
			{a, clean, changed}, {clean, a, changed},
			{a, changed, clean}, {changed, a, clean},
			{clean, changed, a}, {changed, clean, a},
		} {
			got, conflicts, err := SummarizeDistinct(rows, nil)
			if err != nil || conflicts != 1 || !reflect.DeepEqual(got, want) {
				t.Errorf("rows=%+v: report=%+v conflicts=%d err=%v, want 2.5 clean seconds and one conflict", rows, got, conflicts, err)
			}
		}
	})
}

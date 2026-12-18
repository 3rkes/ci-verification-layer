package wasteoverlap

import (
	"math"
	"reflect"
	"slices"
	"testing"
)

func TestSummarizeDistinct(t *testing.T) {
	a := Delivery{"a", Interval{ms(0), ms(7)}}
	copyA := Delivery{"a", Interval{ms(0), ms(7)}}
	b := Delivery{"A", Interval{ms(0), ms(7)}}
	start := Delivery{"a", Interval{StartMS: ms(0)}}
	end := Delivery{"a", Interval{EndMS: ms(7)}}
	for _, tc := range []struct {
		name                            string
		rows                            []Delivery
		assigned, unassigned, conflicts int
		active, occupied                *float64
	}{
		{"equal_redelivery", []Delivery{a, copyA}, 1, 0, 0, seconds(7), seconds(7)},
		{"distinct_opaque_IDs", []Delivery{a, b}, 2, 0, 0, seconds(14), seconds(7)},
		{"equal_partial", []Delivery{start, {"a", Interval{StartMS: ms(0)}}}, 0, 1, 0, nil, nil},
		{"presence_differs_at_zero", []Delivery{end, a}, 0, 1, 1, nil, nil},
		{"changed_end", []Delivery{a, {"a", Interval{ms(0), ms(8)}}}, 0, 1, 1, nil, nil},
		{"complementary_partials", []Delivery{start, end, start}, 0, 1, 1, nil, nil},
		{"clean_sibling", []Delivery{start, end, start, b}, 1, 1, 1, seconds(7), seconds(7)},
		{"permuted_sibling", []Delivery{b, end, start, start}, 1, 1, 1, seconds(7), seconds(7)},
		{"two_conflicts", []Delivery{start, end, a, b, {"A", Interval{}}}, 0, 2, 2, nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, n, err := SummarizeDistinct(tc.rows, ms(10))
			want := Report{KnownActiveSeconds: tc.active, KnownOccupiedSeconds: tc.occupied, JobWallSeconds: seconds(10), Assigned: tc.assigned, Unassigned: tc.unassigned}
			if err != nil || n != tc.conflicts || !reflect.DeepEqual(got, want) {
				t.Fatalf("got %+v, conflicts %d, err %v, want %+v, conflicts %d", got, n, err, want, tc.conflicts)
			}
		})
	}
}

func TestDistinctRejectsInvalidDelivery(t *testing.T) {
	for name, row := range map[string]Delivery{
		"missing_ID":     {"", Interval{}},
		"negative_start": {"a", Interval{StartMS: ms(-1)}},
		"negative_end":   {"a", Interval{EndMS: ms(-1)}},
		"reversed":       {"a", Interval{ms(7), ms(0)}},
	} {
		t.Run(name, func(t *testing.T) {
			rows := []Delivery{{"a", Interval{}}, {"a", Interval{ms(0), ms(7)}}, row}
			if got, n, err := SummarizeDistinct(rows, nil); err == nil || got != (Report{}) || n != 0 {
				t.Fatalf("expected rejection after conflict, got %+v, %d, %v", got, n, err)
			}
		})
	}
}

func TestDistinctTimingMixed(t *testing.T) {
	fixture := func() []Delivery {
		a := Delivery{"a", Interval{ms(0), ms(7)}}
		b := Delivery{"b", Interval{ms(5), ms(10)}}
		long := Delivery{"x", Interval{ms(0), ms(1000)}}
		return []Delivery{long, a, b, a, {"empty", Interval{}}, {"x", Interval{ms(0), ms(1)}},
			{"start", Interval{StartMS: ms(0)}}, {"end", Interval{EndMS: ms(8)}}, b, long}
	}
	for _, tc := range []struct {
		name    string
		wall    *int64
		seconds *float64
		verdict WallVerdict
	}{
		{"wall9", ms(9), seconds(9), WallExceeds},
		{"wall10", ms(10), seconds(10), WallWithin},
		{"absent", nil, nil, WallUnknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := DistinctTiming{
				Report:    Report{KnownActiveSeconds: seconds(12), KnownOccupiedSeconds: seconds(10), JobWallSeconds: tc.seconds, Assigned: 2, Unassigned: 4},
				Gaps:      EndpointGaps{MissingStartOnly: 1, MissingEndOnly: 1, MissingBoth: 1},
				Conflicts: 1, Wall: tc.verdict,
			}
			rows, original := fixture(), fixture()
			var wallBefore int64
			if tc.wall != nil {
				wallBefore = *tc.wall
			}
			for i := 0; i < 2; i++ {
				got, err := SummarizeDistinctTiming(rows, tc.wall)
				if err != nil || !reflect.DeepEqual(got, want) {
					t.Fatalf("order %d: got %+v, %v, want %+v", i, got, err, want)
				}
				legacy, n, err := SummarizeDistinct(rows, tc.wall)
				g := got.Gaps
				if err != nil || !reflect.DeepEqual(legacy, got.Report) || n != got.Conflicts || legacy.Unassigned != n+g.MissingBoth+g.MissingStartOnly+g.MissingEndOnly {
					t.Fatalf("legacy projection: %+v, %d, %v", legacy, n, err)
				}
				if !reflect.DeepEqual(rows, original) || (tc.wall != nil && *tc.wall != wallBefore) {
					t.Fatal("input changed")
				}
				slices.Reverse(rows)
				slices.Reverse(original)
			}
		})
	}
}

func TestDistinctTimingAllConflict(t *testing.T) {
	rows := []Delivery{{"x", Interval{}}, {"x", Interval{ms(0), ms(12)}}}
	got, err := SummarizeDistinctTiming(rows, ms(1))
	want := DistinctTiming{Report: Report{JobWallSeconds: seconds(1), Unassigned: 1}, Conflicts: 1, Wall: WallUnknown}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, %v, want %+v", got, err, want)
	}
}

func TestDistinctTimingExactWall(t *testing.T) {
	rows := []Delivery{{"x", Interval{ms(0), ms(math.MaxInt64)}}}
	got, err := SummarizeDistinctTiming(rows, ms(math.MaxInt64-1))
	if err != nil || got.Wall != WallExceeds {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestDistinctTimingErrors(t *testing.T) {
	for name, last := range map[string]Delivery{
		"invalid_late_redelivery": {"x", Interval{ms(7), ms(1)}},
		"active_overflow":         {"extra", Interval{ms(0), ms(1)}},
	} {
		t.Run(name, func(t *testing.T) {
			rows := []Delivery{{"x", Interval{}}, {"x", Interval{ms(0), ms(1)}}, {"full", Interval{ms(0), ms(math.MaxInt64)}}, last}
			if got, err := SummarizeDistinctTiming(rows, ms(1)); err == nil || got != (DistinctTiming{}) {
				t.Fatalf("got %+v, %v", got, err)
			}
			if got, n, err := SummarizeDistinct(rows, ms(1)); err == nil || got != (Report{}) || n != 0 {
				t.Fatalf("legacy got %+v, %d, %v", got, n, err)
			}
		})
	}
}

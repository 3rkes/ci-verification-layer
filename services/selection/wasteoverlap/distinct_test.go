package wasteoverlap

import (
	"reflect"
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

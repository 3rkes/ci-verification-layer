package wasteoverlap

import (
	"math"
	"reflect"
	"testing"
)

func TestSummarizeWithWallCheck(t *testing.T) {
	span := func(start, end int64) Interval { return Interval{ms(start), ms(end)} }
	for _, tc := range []struct {
		name  string
		tests []Interval
		wall  *int64
		want  WallVerdict
	}{
		{"parallel_offset", []Interval{span(100, 110), span(100, 110)}, ms(10), WallWithin},
		{"disjoint_eleven", []Interval{span(30, 36), span(0, 5)}, ms(10), WallExceeds},
		{"unsorted_nested_overlap", []Interval{span(9, 14), span(4, 12), span(5, 6)}, ms(10), WallWithin},
		{"max_int_one_over", []Interval{span(0, math.MaxInt64)}, ms(math.MaxInt64 - 1), WallExceeds},
		{"missing_wall", []Interval{span(0, 1)}, nil, WallUnknown},
		{"no_complete", []Interval{{StartMS: ms(1)}, {EndMS: ms(2)}}, ms(1), WallUnknown},
		{"zero", []Interval{span(42, 42)}, ms(0), WallWithin},
		{"partial_within", []Interval{{}, span(7, 9)}, ms(3), WallWithin},
		{"partial_exceeds", []Interval{span(7, 9), {}}, ms(1), WallExceeds},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want, err := Summarize(tc.tests, tc.wall)
			if err != nil {
				t.Fatal(err)
			}
			before := append([]Interval(nil), tc.tests...)
			got, v, err := SummarizeWithWallCheck(tc.tests, tc.wall)
			if err != nil || v != tc.want || !reflect.DeepEqual(got, want) {
				t.Fatalf("got %+v, %q, %v; want %+v, %q, nil", got, v, err, want, tc.want)
			}
			if !reflect.DeepEqual(before, tc.tests) {
				t.Fatal("changed input intervals")
			}
		})
	}
}

func TestWallCheckValidation(t *testing.T) {
	for _, tc := range []struct {
		name  string
		tests []Interval
		wall  *int64
	}{
		{"negative_wall", nil, ms(-1)},
		{"negative_partial", []Interval{{StartMS: ms(-1)}}, nil},
		{"reversed", []Interval{{ms(2), ms(1)}}, ms(1)},
		{"active_overflow", []Interval{{ms(0), ms(math.MaxInt64)}, {ms(0), ms(1)}}, ms(1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, want := Summarize(tc.tests, tc.wall)
			got, v, err := SummarizeWithWallCheck(tc.tests, tc.wall)
			if err == nil || want == nil || err.Error() != want.Error() || got != (Report{}) || v != WallUnknown {
				t.Fatalf("got %+v, %q, %v; want empty report, unknown, %v", got, v, err, want)
			}
		})
	}
}

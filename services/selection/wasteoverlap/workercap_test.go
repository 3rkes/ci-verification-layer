package wasteoverlap

import (
	"math"
	"reflect"
	"testing"
)

func TestWorkerCap(t *testing.T) {
	ms := func(x int64) *int64 { return &x }
	span := func(a, b int64) Interval { return Interval{ms(a), ms(b)} }
	one, two := 1, 2
	yes, no := true, false
	const high = 1<<53 + 1
	for _, tc := range []struct {
		name  string
		rows  []Interval
		limit *int
		want  WorkerCapReport
	}{
		{"three_at_two", []Interval{span(0, 10), span(2, 8), span(4, 12)}, &two, WorkerCapReport{3, 0, ms(4), &no}},
		{"touching_and_empty", []Interval{span(0, 3), span(3, 5), span(2, 2)}, &one, WorkerCapReport{1, 0, ms(0), &yes}},
		{"partial_breach", []Interval{span(1, 6), span(2, 4), {StartMS: ms(0)}}, &one, WorkerCapReport{2, 1, ms(2), &no}},
		{"partial_unknown", []Interval{span(0, 3), {EndMS: ms(2)}, {}}, &one, WorkerCapReport{1, 2, ms(0), nil}},
		{"unknown_limit", []Interval{span(0, 2), span(0, 2)}, nil, WorkerCapReport{2, 0, nil, nil}},
		{"large_offsets", []Interval{span(0, math.MaxInt64), span(high, high+1), span(high, high+1), span(high+3, high+5)}, &one, WorkerCapReport{3, 0, ms(3), &no}},
		{"empty_pool", nil, &one, WorkerCapReport{0, 0, ms(0), &yes}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for pass := 0; pass < 2; pass++ {
				var before []Interval
				for _, r := range tc.rows {
					if r.StartMS != nil {
						r.StartMS = ms(*r.StartMS)
					}
					if r.EndMS != nil {
						r.EndMS = ms(*r.EndMS)
					}
					before = append(before, r)
				}
				got, err := CheckWorkerCap(tc.rows, tc.limit)
				if err != nil || !reflect.DeepEqual(got, tc.want) {
					t.Fatalf("pass %d: got %+v, %v, want %+v", pass, got, err, tc.want)
				}
				if !reflect.DeepEqual(before, tc.rows) || one != 1 || two != 2 {
					t.Fatal("input changed")
				}
				for i, j := 0, len(tc.rows)-1; i < j; i, j = i+1, j-1 {
					tc.rows[i], tc.rows[j] = tc.rows[j], tc.rows[i]
				}
			}
		})
	}
}

func TestWorkerCapInvalid(t *testing.T) {
	a, b, bad := int64(0), int64(1), int64(-1)
	for _, tc := range []struct {
		name  string
		limit int
		row   Interval
	}{
		{"zero_limit", 0, Interval{}},
		{"negative_limit", -1, Interval{}},
		{"negative_start", 1, Interval{StartMS: &bad}},
		{"negative_end", 1, Interval{EndMS: &bad}},
		{"reversed", 1, Interval{&b, &a}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := CheckWorkerCap([]Interval{{&a, &b}, {&a, &b}, {}, tc.row}, &tc.limit)
			if err == nil || got != (WorkerCapReport{}) {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
}

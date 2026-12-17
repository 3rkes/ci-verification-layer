package wasteoverlap

import (
	"math"
	"reflect"
	"slices"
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

func TestWorkerCapDetailedPartition(t *testing.T) {
	ms := func(x int64) *int64 { return &x }
	span := func(a, b int64) Interval { return Interval{ms(a), ms(b)} }
	one, two := 1, 2
	yes, no := true, false
	nested := []Interval{span(0, 10), span(1, 9), span(3, 7), span(4, 6)}
	for _, tc := range []struct {
		name  string
		rows  []Interval
		limit *int
		want  WorkerCapDetail
	}{
		{"peak_four", nested, &two, WorkerCapDetail{4, 0, ms(10), ms(6), ms(4), &no}},
		{"proven_despite_missing", append(nested, Interval{}), &two, WorkerCapDetail{4, 1, ms(10), ms(6), ms(4), &no}},
		{"incomplete_within", []Interval{nested[0], nested[1], {StartMS: ms(2)}}, &two, WorkerCapDetail{2, 1, ms(10), ms(10), ms(0), nil}},
		{"touching_and_gap", []Interval{span(1, 3), span(3, 5), span(8, 10)}, &one, WorkerCapDetail{1, 0, ms(6), ms(6), ms(0), &yes}},
		{"unknown_capacity", nested, nil, WorkerCapDetail{4, 0, ms(10), nil, nil, nil}},
		{"measured_zero", []Interval{span(5, 5)}, &one, WorkerCapDetail{0, 0, ms(0), ms(0), ms(0), &yes}},
		{"untimed", []Interval{{}}, &one, WorkerCapDetail{Incomplete: 1}},
		{"empty", nil, &one, WorkerCapDetail{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wantLegacy := WorkerCapReport{tc.want.Peak, tc.want.Incomplete, tc.want.AboveLimitMS, tc.want.Compliant}
			if tc.want.OccupiedMS == nil {
				wantLegacy.AboveLimitMS = ms(0)
				if len(tc.rows) == 0 {
					wantLegacy.Compliant = &yes
				}
			}
			for pass := 0; pass < 2; pass++ {
				var rows []Interval
				for _, r := range tc.rows {
					if r.StartMS != nil {
						r.StartMS = ms(*r.StartMS)
					}
					if r.EndMS != nil {
						r.EndMS = ms(*r.EndMS)
					}
					rows = append(rows, r)
				}
				if pass == 1 {
					slices.Reverse(rows)
				}
				before := slices.Clone(rows)
				got, err := CheckWorkerCapDetailed(rows, tc.limit)
				if err != nil || !reflect.DeepEqual(got, tc.want) {
					t.Fatalf("detail %+v, err %v", got, err)
				}
				legacy, err := CheckWorkerCap(rows, tc.limit)
				if err != nil || !reflect.DeepEqual(legacy, wantLegacy) {
					t.Fatalf("legacy %+v, err %v", legacy, err)
				}
				if !slices.Equal(rows, before) || one != 1 || two != 2 {
					t.Fatal("input changed")
				}
				if pass == 1 {
					slices.Reverse(rows)
				}
				if !reflect.DeepEqual(rows, tc.rows) {
					t.Fatal("endpoint changed")
				}
			}
		})
	}
}

func TestWorkerCapDetailedRejectsInvalidEvidence(t *testing.T) {
	a, b, bad := int64(12345), int64(98765), int64(-12345)
	for _, tc := range []struct {
		name    string
		limit   int
		last    Interval
		message string
	}{
		{"zero_limit", 0, Interval{}, "worker limit must be positive"},
		{"negative_limit", -1, Interval{}, "worker limit must be positive"},
		{"late_negative", 1, Interval{EndMS: &bad}, "negative offset"},
		{"late_reversed", 1, Interval{&b, &a}, "reversed interval"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows := []Interval{{&a, &b}, {&a, &b}, {}, tc.last}
			got, err := CheckWorkerCapDetailed(rows, &tc.limit)
			if got != (WorkerCapDetail{}) || err == nil || err.Error() != tc.message {
				t.Fatalf("detail %+v, err %v", got, err)
			}
			old, err := CheckWorkerCap(rows, &tc.limit)
			if old != (WorkerCapReport{}) || err == nil || err.Error() != tc.message {
				t.Fatalf("legacy %+v, err %v", old, err)
			}
		})
	}
}

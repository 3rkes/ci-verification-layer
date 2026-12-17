package wasteoverlap

import (
	"math"
	"reflect"
	"slices"
	"testing"
)

func TestSummarizeWorkerExcess1194(t *testing.T) {
	ms := func(v int64) *int64 { return &v }
	span := func(a, b int64) Interval { return Interval{ms(a), ms(b)} }
	one, two, zero, negative := 1, 2, 0, -1
	const high = math.MaxInt64
	full := span(0, high)
	for _, tc := range []struct {
		name           string
		rows           []Interval
		limit          *int
		wall, weighted *int64
		incomplete     int
		invalid        bool
	}{
		{"triple", []Interval{span(0, 10), span(0, 10), span(0, 10)}, &one, ms(10), ms(20), 0, false},
		{"changing_depth", []Interval{span(2, 8), span(0, 10), span(4, 9), span(5, 7), {}}, &two, ms(4), ms(6), 1, false},
		{"touching", []Interval{span(0, 5), span(5, 10), span(5, 5)}, &one, ms(0), ms(0), 0, false},
		{"measured_zero", []Interval{span(3, 3)}, &one, ms(0), ms(0), 0, false},
		{"unknown", []Interval{full, full, {}}, nil, nil, nil, 1, false},
		{"empty", nil, &one, nil, nil, 0, false},
		{"unavailable", []Interval{{StartMS: ms(2)}, {EndMS: ms(4)}, {}}, &one, nil, nil, 3, false},
		{"exact_max", []Interval{full, full}, &one, ms(high), ms(high), 0, false},
		{"product_overflow", []Interval{full, full, full, {}}, &one, ms(high), nil, 1, false},
		{"sum_overflow", []Interval{full, full, span(high-1, high), {}}, &one, ms(high), nil, 1, false},
		{"zero_limit", nil, &zero, nil, nil, 0, true},
		{"negative_limit", []Interval{full}, &negative, nil, nil, 0, true},
		{"reversed", []Interval{full, full, {}, span(4, 3)}, &one, nil, nil, 0, true},
		{"negative_partial", []Interval{full, {EndMS: ms(-1)}}, nil, nil, nil, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var first WorkerExcessSummary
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
				var limit *int
				if tc.limit != nil {
					v := *tc.limit
					limit = &v
				}
				got, err := SummarizeWorkerExcess(rows, limit)
				if pass == 1 {
					slices.Reverse(rows)
				}
				if !reflect.DeepEqual(rows, tc.rows) || !reflect.DeepEqual(limit, tc.limit) {
					t.Fatal("inputs changed")
				}
				if tc.invalid {
					if err == nil || !reflect.DeepEqual(got, WorkerExcessSummary{}) {
						t.Fatalf("expected atomic rejection, got %+v, %v", got, err)
					}
					continue
				}
				if err != nil {
					t.Fatal(err)
				}
				detail, err := CheckWorkerCapDetailed(tc.rows, tc.limit)
				if err != nil || !reflect.DeepEqual(got.WorkerCapDetail, detail) || got.Incomplete != tc.incomplete {
					t.Fatalf("unexpected cap detail %+v, %v", got.WorkerCapDetail, err)
				}
				if !reflect.DeepEqual(got.AboveLimitMS, tc.wall) || !reflect.DeepEqual(got.ExcessWorkerMS, tc.weighted) {
					t.Fatalf("unexpected durations: wall %v, weighted %v", got.AboveLimitMS, got.ExcessWorkerMS)
				}
				if pass == 1 && !reflect.DeepEqual(first, got) {
					t.Fatal("result changed with row order")
				}
				first = got
			}
		})
	}
}

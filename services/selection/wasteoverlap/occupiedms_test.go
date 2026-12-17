package wasteoverlap

import (
	"math"
	"reflect"
	"slices"
	"testing"
)

func TestExactOccupancy(t *testing.T) {
	const high = 1 << 53
	span := func(a, b int64) Interval { return Interval{ms(a), ms(b)} }
	for _, tc := range []struct {
		name    string
		rows    []Interval
		want    *int64
		missing int
		invalid bool
	}{
		{"parallel_overflow", []Interval{span(0, math.MaxInt64), span(0, math.MaxInt64)}, ms(math.MaxInt64), 0, false},
		{"nested_touching_and_empty", []Interval{span(4, 6), span(1, 8), span(8, 12), span(20, 20), {}}, ms(11), 1, false},
		{"one_ms_gap_above_2pow53", []Interval{span(high+4, high+7), span(0, high+3)}, ms(high + 6), 0, false},
		{"missing", []Interval{{}, {StartMS: ms(1)}, {EndMS: ms(2)}}, nil, 3, false},
		{"measured_empty", []Interval{span(3, 3)}, ms(0), 0, false},
		{"no_rows", nil, nil, 0, false},
		{"negative_start", []Interval{{}, span(1, 2), span(-1, 2)}, nil, 0, true},
		{"negative_missing_start", []Interval{{}, span(1, 2), {EndMS: ms(-1)}}, nil, 0, true},
		{"negative_missing_end", []Interval{{}, span(1, 2), {StartMS: ms(-1)}}, nil, 0, true},
		{"reversed", []Interval{{}, span(1, 2), span(6, 5)}, nil, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows := slices.Clone(tc.rows)
			for range 2 {
				before := slices.Clone(rows)
				values := slices.Clone(rows)
				for i, row := range rows {
					if row.StartMS != nil {
						values[i].StartMS = ms(*row.StartMS)
					}
					if row.EndMS != nil {
						values[i].EndMS = ms(*row.EndMS)
					}
				}
				got, err := ExactOccupancy(rows)
				if !slices.Equal(rows, before) || !reflect.DeepEqual(rows, values) {
					t.Fatal("input mutated")
				}
				if (err != nil) != tc.invalid || !reflect.DeepEqual(got, Occupancy{tc.want, tc.missing}) {
					t.Fatalf("occupied=%v unassigned=%d error=%v", got.OccupiedMS, got.Unassigned, err)
				}
				slices.Reverse(rows)
			}
		})
	}
}

func TestExactOccupancyDiscreteOracle(t *testing.T) {
	var spans []Interval
	for a := int64(0); a <= 4; a++ {
		for b := a; b <= 4; b++ {
			spans = append(spans, Interval{ms(a), ms(b)})
		}
	}
	for _, a := range spans {
		for _, b := range spans {
			for _, c := range spans {
				rows := []Interval{a, b, c}
				var want int64
				for tick := int64(0); tick < 4; tick++ {
					for _, row := range rows {
						if *row.StartMS <= tick && tick < *row.EndMS {
							want++
							break
						}
					}
				}
				got, err := ExactOccupancy(rows)
				if err != nil || got.OccupiedMS == nil || *got.OccupiedMS != want || got.Unassigned != 0 {
					t.Fatalf("expected %d occupied ms, got %+v, error %v", want, got, err)
				}
			}
		}
	}
}

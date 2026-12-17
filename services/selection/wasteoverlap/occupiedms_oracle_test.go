package wasteoverlap_test

import (
	"math"
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/wasteoverlap"
)

func TestExactOccupancyBitmap1232(t *testing.T) {
	const missing = -1
	type span struct{ start, end int }
	var domain []span
	for start := missing; start <= 4; start++ {
		for end := missing; end <= 4; end++ {
			domain = append(domain, span{start, end})
		}
	}

	check := func(triple [3]span) {
		// Cell i represents [i, i+1) before translation.
		var covered [4]bool
		var unassigned int
		var reversed bool
		for _, s := range triple {
			switch {
			case s.start == missing || s.end == missing:
				unassigned++
			case s.start > s.end:
				reversed = true
			default:
				for i := s.start; i < s.end; i++ {
					covered[i] = true
				}
			}
		}
		var want int64
		for _, occupied := range covered {
			if occupied {
				want++
			}
		}

		for _, base := range []int64{0, math.MaxInt64 - 4} {
			offset := func(i int) *int64 {
				if i == missing {
					return nil
				}
				ms := base + int64(i)
				return &ms
			}
			var rows [3]wasteoverlap.Interval
			for i, s := range triple {
				rows[i] = wasteoverlap.Interval{StartMS: offset(s.start), EndMS: offset(s.end)}
			}
			got, err := wasteoverlap.ExactOccupancy(rows[:])
			if reversed {
				if err == nil {
					t.Fatalf("%v base %d: accepted reversed interval", triple, base)
				}
				continue
			}
			if err != nil {
				t.Fatalf("%v base %d: %v", triple, base, err)
			}
			if got.Unassigned != unassigned {
				t.Fatalf("%v base %d: unassigned %d, want %d", triple, base, got.Unassigned, unassigned)
			}
			wantNil := unassigned == len(triple)
			if (got.OccupiedMS == nil) != wantNil {
				t.Fatalf("%v base %d: nil occupancy = %t, want %t", triple, base, got.OccupiedMS == nil, wantNil)
			}
			if !wantNil && *got.OccupiedMS != want {
				t.Fatalf("%v base %d: occupied %d ms, want %d", triple, base, *got.OccupiedMS, want)
			}
		}
	}

	for _, a := range domain {
		for _, b := range domain {
			for _, c := range domain {
				check([3]span{a, b, c})
			}
		}
	}
}

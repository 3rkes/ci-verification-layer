package wasteoverlap

import "testing"

func TestCapMarginal1422(t *testing.T) {
	span := func(start, end int64) Interval {
		return Interval{StartMS: &start, EndMS: &end}
	}
	staggered := []Interval{span(0, 9), span(2, 11), span(3, 7), span(5, 9), span(9, 13), span(15, 16)}
	var start, end int64 = 1, 14
	partial := []Interval{{StartMS: &start}, {EndMS: &end}, {}}

	for _, tc := range []struct {
		name string
		rows []Interval
	}{
		{"staggered", staggered},
		{"mixed_incomplete", append(staggered, partial...)},
		{"measured_zero", []Interval{span(5, 5)}},
		{"incomplete_only", partial},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Count each millisecond independently of the helpers' boundary sweeps.
			var depth [16]int
			incomplete := 0
			for _, row := range tc.rows {
				if row.StartMS == nil || row.EndMS == nil {
					incomplete++
					continue
				}
				for ms := *row.StartMS; ms < *row.EndMS; ms++ {
					depth[ms]++
				}
			}
			peak := 0
			var occupied int64
			for _, n := range depth {
				peak = max(peak, n)
				if n > 0 {
					occupied++
				}
			}

			// Include two caps above peak to check the zero marginal there too.
			var previousExcess, previousAbove int64
			for k := 1; k <= peak+2; k++ {
				got, err := SummarizeWorkerExcess(tc.rows, &k)
				if err != nil {
					t.Fatalf("cap %d: %v", k, err)
				}
				if got.Peak != peak || got.Incomplete != incomplete {
					t.Fatalf("cap %d: peak/incomplete = %d/%d, want %d/%d", k, got.Peak, got.Incomplete, peak, incomplete)
				}
				if incomplete == len(tc.rows) {
					if got.OccupiedMS != nil || got.WithinLimitMS != nil || got.AboveLimitMS != nil || got.ExcessWorkerMS != nil || got.Compliant != nil {
						t.Fatalf("cap %d: expected unknown measurements and compliance, got %+v", k, got)
					}
					continue
				}

				var above, excess int64
				for _, n := range depth {
					if n > k {
						above++
						excess += int64(n - k)
					}
				}
				check := func(name string, value *int64, want int64) {
					t.Helper()
					if value == nil {
						t.Fatalf("cap %d: %s unknown, want %d", k, name, want)
					}
					if *value != want {
						t.Fatalf("cap %d: %s = %d, want %d", k, name, *value, want)
					}
				}
				check("occupied ms", got.OccupiedMS, occupied)
				check("within ms", got.WithinLimitMS, occupied-above)
				check("above ms", got.AboveLimitMS, above)
				check("excess worker-ms", got.ExcessWorkerMS, excess)
				if k > 1 {
					if delta := previousExcess - *got.ExcessWorkerMS; delta != previousAbove {
						t.Fatalf("caps %d to %d: excess decreased by %d, want %d", k-1, k, delta, previousAbove)
					}
				}
				previousExcess, previousAbove = *got.ExcessWorkerMS, *got.AboveLimitMS
			}
		})
	}
}

package wasteoverlap

import (
	"math"
	"testing"
)

type span1281 struct{ start, end int64 }

func TestWorkerExcess1281Ticks(t *testing.T) {
	var spans []span1281
	for start := int64(0); start <= 4; start++ {
		for end := start; end <= 4; end++ {
			spans = append(spans, span1281{start, end})
		}
	}
	for _, tc := range []struct {
		name       string
		base       int64
		incomplete bool
	}{
		{"origin", 0, false},
		{"near_max", math.MaxInt64 - 4, false},
		{"with_incomplete", 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, a := range spans {
				for _, b := range spans {
					for _, c := range spans {
						checkTicks1281(t, [3]span1281{a, b, c}, tc.base, tc.incomplete)
					}
				}
			}
		})
	}
}

func checkTicks1281(t *testing.T, spans [3]span1281, base int64, partial bool) {
	t.Helper()
	var rows []Interval
	var activeMS int64
	var depth [4]int
	for _, s := range spans {
		start, end := base+s.start, base+s.end
		rows = append(rows, Interval{StartMS: &start, EndMS: &end})
		activeMS += s.end - s.start
		// Count individual half-open ticks before translating the clock.
		for tick := s.start; tick < s.end; tick++ {
			depth[tick]++
		}
	}
	incomplete := 0
	if partial {
		end := base + 4
		rows = append(rows, Interval{StartMS: &base}, Interval{EndMS: &end}, Interval{})
		incomplete = 3
	}
	for limit := 1; limit <= 3; limit++ {
		var occupied, above, weighted int64
		peak := 0
		for _, n := range depth {
			peak = max(peak, n)
			if n > 0 {
				occupied++
			}
			if n > limit {
				above++
				weighted += int64(n - limit)
			}
		}
		got, err := SummarizeWorkerExcess(rows, &limit)
		if err != nil || got.Peak != peak || got.Incomplete != incomplete || got.OccupiedMS == nil || got.AboveLimitMS == nil || got.ExcessWorkerMS == nil {
			t.Fatalf("spans %v cap %d: got %+v, err %v; want peak %d, incomplete %d and measured times", spans, limit, got, err, peak, incomplete)
		}
		if *got.OccupiedMS != occupied || *got.AboveLimitMS != above || *got.ExcessWorkerMS != weighted {
			t.Fatalf("spans %v cap %d: occupied/above/worker-ms = %d/%d/%d, want %d/%d/%d", spans, limit, *got.OccupiedMS, *got.AboveLimitMS, *got.ExcessWorkerMS, occupied, above, weighted)
		}
		if limit == 1 && *got.ExcessWorkerMS != activeMS-occupied {
			t.Fatalf("spans %v cap one: excess %d, want active %d minus union %d", spans, *got.ExcessWorkerMS, activeMS, occupied)
		}
	}
}

func TestWorkerExcess1281IncompleteOnly(t *testing.T) {
	start, end := int64(0), int64(4)
	rows := []Interval{{StartMS: &start}, {EndMS: &end}, {}}
	for limit := 1; limit <= 3; limit++ {
		got, err := SummarizeWorkerExcess(rows, &limit)
		if err != nil || got.Incomplete != len(rows) || got.Peak != 0 || got.OccupiedMS != nil || got.AboveLimitMS != nil || got.ExcessWorkerMS != nil {
			t.Fatalf("cap %d: want unknown times for incomplete rows, got %+v, err %v", limit, got, err)
		}
	}
}

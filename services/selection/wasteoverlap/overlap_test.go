package wasteoverlap

import "testing"

func ms(n int64) *int64 { return &n }

func TestSyntheticTiming(t *testing.T) {
	for _, tc := range []struct {
		name             string
		tests            []Interval
		active, occupied float64
		unassigned       int
	}{
		{"sequential", []Interval{{ms(0), ms(8000)}, {ms(9000), ms(16000)}}, 15, 15, 0},
		{"overlap", []Interval{{ms(5000), ms(12000)}, {ms(0), ms(8000)}}, 15, 12, 0},
		{"partial", []Interval{{ms(0), ms(8000)}, {ms(5000), nil}}, 8, 8, 1},
		{"nested", []Interval{{ms(1000), ms(2000)}, {ms(0), ms(8000)}}, 9, 8, 0},
		{"observed zero", []Interval{{ms(0), ms(0)}}, 0, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := Summarize(tc.tests, ms(20000))
			if err != nil || r.KnownActiveSeconds == nil || *r.KnownActiveSeconds != tc.active ||
				r.KnownOccupiedSeconds == nil || *r.KnownOccupiedSeconds != tc.occupied ||
				r.JobWallSeconds == nil || *r.JobWallSeconds != 20 || r.Unassigned != tc.unassigned ||
				r.Assigned != len(tc.tests)-tc.unassigned {
				t.Fatalf("unexpected report %+v, error %v", r, err)
			}
		})
	}
	t.Run("unknown", func(t *testing.T) {
		r, err := Summarize([]Interval{{nil, ms(8000)}}, nil)
		if err != nil || r.KnownActiveSeconds != nil || r.KnownOccupiedSeconds != nil || r.JobWallSeconds != nil || r.Unassigned != 1 {
			t.Fatalf("unexpected report %+v, error %v", r, err)
		}
	})
}

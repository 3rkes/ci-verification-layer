// From services/selection: go test -count=1 -v ./wastetimingerrors -run '^TestTimingErrors$'
package wastetimingerrors_test

import (
	"math"
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/wasteoverlap"
)

func TestTimingErrors(t *testing.T) {
	ms := func(n int64) *int64 { return &n }
	span := func(start, end int64) wasteoverlap.Interval {
		return wasteoverlap.Interval{StartMS: ms(start), EndMS: ms(end)}
	}
	before, after := span(0, 10), span(20, 30)
	long := span(0, math.MaxInt64-1)

	for _, tc := range []struct {
		name string
		rows []wasteoverlap.Interval
		wall *int64
	}{
		{"reversed", []wasteoverlap.Interval{before, span(18, 12), after}, ms(30)},
		{"negative start only", []wasteoverlap.Interval{before, {StartMS: ms(-1)}, after}, ms(30)},
		{"negative end only", []wasteoverlap.Interval{before, {EndMS: ms(-1)}, after}, ms(30)},
		{"negative wall", []wasteoverlap.Interval{before, after}, ms(-1)},
		// The second span is fully covered, but the active sum exceeds MaxInt64.
		{"active overflow", []wasteoverlap.Interval{long, span(0, 2)}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := wasteoverlap.Summarize(tc.rows, tc.wall)
			if err == nil || got != (wasteoverlap.Report{}) {
				t.Fatalf("got %+v, err %v; want zero report and an error", got, err)
			}
		})
	}

	t.Run("active at MaxInt64", func(t *testing.T) {
		got, err := wasteoverlap.Summarize([]wasteoverlap.Interval{long, span(0, 1)}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if got.Assigned != 2 || got.Unassigned != 0 || got.JobWallSeconds != nil {
			t.Fatalf("want two assignments and unknown wall time, got %+v", got)
		}
		// A millisecond is below float64 resolution at this scale.
		for name, seconds := range map[string]*float64{
			"active":   got.KnownActiveSeconds,
			"occupied": got.KnownOccupiedSeconds,
		} {
			if seconds == nil {
				t.Fatalf("missing %s time", name)
			}
			if !(*seconds > 9.22e15 && *seconds < 9.23e15) {
				t.Errorf("%s time = %g s, want approximately 9.223e15 s", name, *seconds)
			}
		}
	})
}

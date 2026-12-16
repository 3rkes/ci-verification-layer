// From services/selection: go test -count=1 -v ./wasteclockprecision -run '^TestClockPrecision$'
package wasteclockprecision_test

import (
	"math"
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/wasteoverlap"
)

func TestClockPrecision(t *testing.T) {
	for _, offset := range []int64{0, 1<<53 + 1, math.MaxInt64 - 12} {
		span := func(start, end int64) wasteoverlap.Interval {
			start += offset
			end += offset
			return wasteoverlap.Interval{StartMS: &start, EndMS: &end}
		}
		got, err := wasteoverlap.Summarize([]wasteoverlap.Interval{
			span(0, 3), span(2, 7), span(10, 12),
		}, nil)
		if err != nil {
			t.Errorf("offset %d: Summarize: %v", offset, err)
			continue
		}
		if got.Assigned != 3 || got.Unassigned != 0 || got.JobWallSeconds != nil {
			t.Errorf("offset %d: got %+v, want 3 assigned, 0 unassigned and nil wall", offset, got)
		}

		// Active time is 3 + 5 + 2 ms. The first two spans share 1 ms.
		check := func(name string, seconds *float64, want float64) {
			t.Helper()
			if seconds == nil {
				t.Errorf("offset %d: %s is nil, want %g seconds", offset, name, want)
			} else if *seconds != want {
				t.Errorf("offset %d: %s is %g seconds, want %g", offset, name, *seconds, want)
			}
		}
		check("active", got.KnownActiveSeconds, 0.010)
		check("occupied", got.KnownOccupiedSeconds, 0.009)
	}
}

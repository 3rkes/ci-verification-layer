// From services/selection: go test -count=1 -v ./wasteendpointpairing -run '^TestEndpointPairing$'
package wasteendpointpairing_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/wasteoverlap"
)

func TestEndpointPairing(t *testing.T) {
	var start, end, seven, nine, wall int64 = 3, 13, 7, 9, 21
	a := wasteoverlap.Interval{StartMS: &start}
	b := wasteoverlap.Interval{EndMS: &end}
	c := wasteoverlap.Interval{}
	zero, twoMS := 0.0, 0.002

	check := func(name string, rows []wasteoverlap.Interval, assigned int, subtotal *float64) {
		t.Run(name, func(t *testing.T) {
			got, err := wasteoverlap.Summarize(rows, &wall)
			if err != nil {
				t.Fatal(err)
			}
			if got.Assigned != assigned || got.Unassigned != 3 {
				t.Errorf("assigned/unassigned = %d/%d, want %d/3", got.Assigned, got.Unassigned, assigned)
			}
			checkSeconds := func(field string, got, want *float64) {
				t.Helper()
				switch {
				case got == nil && want != nil:
					t.Errorf("%s = nil, want %g", field, *want)
				case got != nil && want == nil:
					t.Errorf("%s = %g, want nil", field, *got)
				case got != nil && *got != *want:
					t.Errorf("%s = %g, want %g", field, *got, *want)
				}
			}
			wallSeconds := 0.021
			checkSeconds("wall", got.JobWallSeconds, &wallSeconds)
			checkSeconds("active", got.KnownActiveSeconds, subtotal)
			checkSeconds("occupied", got.KnownOccupiedSeconds, subtotal)
		})
	}

	for i, rows := range [][]wasteoverlap.Interval{
		{a, b, c}, {a, c, b}, {b, a, c}, {b, c, a}, {c, a, b}, {c, b, a},
	} {
		check(fmt.Sprintf("incomplete/order%d", i), rows, 0, nil)
		for pos := 0; pos <= len(rows); pos++ {
			order := fmt.Sprintf("order%d/position%d", i, pos)
			check("zero/"+order, slices.Insert(rows, pos, wasteoverlap.Interval{StartMS: &seven, EndMS: &seven}), 1, &zero)
			check("positive/"+order, slices.Insert(rows, pos, wasteoverlap.Interval{StartMS: &seven, EndMS: &nine}), 1, &twoMS)
		}
	}
}

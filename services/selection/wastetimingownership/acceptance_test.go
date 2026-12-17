// From services/selection:
// go test -count=1 -v ./wastetimingownership -run '^TestTimingOwnership$'
package wastetimingownership_test

import (
	"reflect"
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/wasteoverlap"
)

func TestTimingOwnership(t *testing.T) {
	ms := func(v int64) *int64 { return &v }
	input := []wasteoverlap.Interval{
		{StartMS: ms(9), EndMS: ms(12)},
		{StartMS: ms(0), EndMS: ms(5)},
		{StartMS: ms(3), EndMS: ms(6)},
		{StartMS: nil, EndMS: ms(8)},
	}
	wall := int64(15)
	beforeWall := wall
	before := make([]wasteoverlap.Interval, len(input))
	for i, span := range input {
		if span.StartMS != nil {
			before[i].StartMS = ms(*span.StartMS)
		}
		if span.EndMS != nil {
			before[i].EndMS = ms(*span.EndMS)
		}
	}

	first, err := wasteoverlap.Summarize(input, &wall)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(input, before) || wall != beforeWall {
		t.Fatal("Summarize changed caller interval order, endpoints or wall time")
	}

	check := func(label string, got wasteoverlap.Report, active, occupied, wallSeconds float64, assigned, unassigned int) {
		t.Helper()
		checkSeconds := func(name string, value *float64, want float64) {
			t.Helper()
			if value == nil {
				t.Errorf("%s %s unknown, want %g seconds", label, name, want)
			} else if *value != want {
				t.Errorf("%s %s = %g, want %g seconds", label, name, *value, want)
			}
		}
		checkSeconds("active", got.KnownActiveSeconds, active)
		checkSeconds("occupied", got.KnownOccupiedSeconds, occupied)
		checkSeconds("wall", got.JobWallSeconds, wallSeconds)
		if got.Assigned != assigned || got.Unassigned != unassigned {
			t.Errorf("%s assigned/unassigned = %d/%d, want %d/%d", label, got.Assigned, got.Unassigned, assigned, unassigned)
		}
	}
	// Durations total 3+5+3 ms. The union is [0,6) and [9,12).
	check("first", first, 0.011, 0.009, 0.015, 3, 1)

	*input[0].StartMS, *input[0].EndMS, wall = 0, 2, 4
	second, err := wasteoverlap.Summarize(input[:1], &wall)
	if err != nil {
		t.Fatal(err)
	}
	check("first after reuse", first, 0.011, 0.009, 0.015, 3, 1)
	check("second", second, 0.002, 0.002, 0.004, 1, 0)
}

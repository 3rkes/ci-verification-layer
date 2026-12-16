// From services/selection: go test -count=1 -v ./wasteoccupancytrace -run '^TestOccupancyTrace$'
package wasteoccupancytrace_test

import (
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/wasteoverlap"
)

type attempt struct{ start, end int64 }

const wallMS int64 = 12

func trace(rows []attempt) (active, occupied int64) {
	for tick := range wallMS {
		var live int64
		for _, row := range rows {
			if row.start <= tick && tick < row.end {
				live++
			}
		}
		active += live
		if live > 0 {
			occupied++
		}
	}
	return active, occupied
}

func checkTrace(t *testing.T, rows []attempt) {
	t.Helper()
	active, occupied := trace(rows)
	input := make([]wasteoverlap.Interval, len(rows))
	for i, row := range rows {
		input[i] = wasteoverlap.Interval{StartMS: &row.start, EndMS: &row.end}
	}
	wall := wallMS
	got, err := wasteoverlap.Summarize(input, &wall)
	if err != nil {
		t.Fatalf("%v: Summarize: %v", rows, err)
	}
	if got.Assigned != len(rows) || got.Unassigned != 0 {
		t.Fatalf("%v: assigned/unassigned = %d/%d, want %d/0", rows, got.Assigned, got.Unassigned, len(rows))
	}
	checkSeconds := func(name string, seconds *float64, ms int64) {
		t.Helper()
		want := float64(ms) / 1000
		if seconds == nil {
			t.Fatalf("%v: %s seconds unknown, want %g", rows, name, want)
		}
		if *seconds != want {
			t.Fatalf("%v: %s seconds = %g, want %g", rows, name, *seconds, want)
		}
	}
	checkSeconds("active", got.KnownActiveSeconds, active)
	checkSeconds("occupied", got.KnownOccupiedSeconds, occupied)
	checkSeconds("wall", got.JobWallSeconds, wallMS)
}

func TestOccupancyTrace(t *testing.T) {
	rows := []attempt{{0, 4}, {0, 2}, {3, 6}, {6, 7}, {9, 10}}
	if active, occupied := trace(rows); active != 11 || occupied != 8 {
		t.Fatalf("reference trace: active/occupied = %d/%d ms, want 11/8", active, occupied)
	}
	var permute func(int)
	permute = func(i int) {
		if i == len(rows) {
			checkTrace(t, rows)
			return
		}
		for j := i; j < len(rows); j++ {
			rows[i], rows[j] = rows[j], rows[i]
			permute(i + 1)
			rows[i], rows[j] = rows[j], rows[i]
		}
	}
	permute(0)

	// All ordered triples, including repeated spans as distinct attempts.
	// [1,4) bridges [0,2) and [3,5), which otherwise leave a gap.
	spans := []attempt{{0, 2}, {0, 1}, {1, 4}, {3, 5}, {5, 6}}
	for _, a := range spans {
		for _, b := range spans {
			for _, c := range spans {
				checkTrace(t, []attempt{a, b, c})
			}
		}
	}
}

package wasteresume

import (
	"maps"
	"reflect"
	"testing"
)

func TestResumeMixedEvidence(t *testing.T) {
	outside := first
	outside.At = scope.End
	job := Row{Key{4, 1, 9}, 11, 4}
	conflict := job
	conflict.Seconds++
	zero := Row{Key{4, 1, 10}, 12, 0}
	positive := Row{Key{4, 1, 11}, 13, 7}

	prefix := Page{Rows: []Row{first, zero}, Next: 2}
	start := Read(scope, map[int]Page{1: prefix}, 1, nil)
	if start.Reason != Pending || start.Resume == nil || !reflect.DeepEqual(start.Rows, prefix.Rows) {
		t.Fatalf("starting read = %+v", start)
	}
	before := *start.Resume
	before.rows = maps.Clone(before.rows)
	retry := scope
	retry.AsOf++
	want := Result{Reason: Invalid, Rows: []Row{zero, positive}}

	// Replay the measured zero across the boundary in every ordering.
	rows := []Row{outside, job, conflict, zero, positive}
	var permute func(int)
	permute = func(i int) {
		if i < len(rows) {
			for j := i; j < len(rows); j++ {
				rows[i], rows[j] = rows[j], rows[i]
				permute(i + 1)
				rows[i], rows[j] = rows[j], rows[i]
			}
			return
		}

		last := Page{Rows: rows, Terminal: true}
		resumed := Read(retry, map[int]Page{2: last}, 1, start.Resume)
		if !reflect.DeepEqual(*start.Resume, before) {
			t.Fatalf("rows %v changed checkpoint from %+v to %+v", rows, before, *start.Resume)
		}
		full := Read(retry, map[int]Page{1: prefix, 2: last}, 2, nil)
		if !reflect.DeepEqual(resumed, want) || !reflect.DeepEqual(full, want) {
			t.Fatalf("rows %v: resumed %+v, uninterrupted %+v, want %+v", rows, resumed, full, want)
		}
	}
	permute(0)
}

package wasteresume

import (
	"reflect"
	"testing"
)

func TestResumedPageLimit(t *testing.T) {
	for _, tc := range []struct {
		name string
		last Page
		want Reason
	}{
		{"terminal", Page{Terminal: true}, Done},
		{"continuation", Page{Next: 65}, Bound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pages := make(map[int]Page)
			var want []Row
			for i := 1; i <= 64; i++ {
				row := Row{Key{uint64(i), 1, 1}, scope.Start, int64(i)}
				want = append(want, row)
				page := Page{Next: i + 1}
				if i == 64 {
					page = tc.last
				}
				page.Rows = []Row{row}
				pages[i] = page
			}

			full := Read(scope, pages, 64, nil)
			var cp *Checkpoint
			seen := 0
			for _, budget := range []int{7, 37, 19} {
				part := Read(scope, pages, budget, cp)
				seen += budget
				if part.Reason != Pending || part.Resume == nil || !reflect.DeepEqual(part.Rows, want[:seen]) {
					t.Fatalf("after page %d: got %+v", seen, part)
				}
				cp = part.Resume
			}
			got := Read(scope, map[int]Page{64: pages[64]}, 1, cp)
			if got.Reason != tc.want || got.Resume != nil || !reflect.DeepEqual(got.Rows, want) {
				t.Fatalf("page 64: want %s with all rows and no checkpoint, got %+v", tc.want, got)
			}
			if !reflect.DeepEqual(got, full) {
				t.Fatalf("resumed %+v differs from uninterrupted %+v", got, full)
			}
		})
	}
}

func TestResumedOversizedPagePreservesRows(t *testing.T) {
	other := Row{Key{5, 1, 8}, 11, 4}
	want := []Row{first, other}
	large := Page{Terminal: true}
	for i := 0; i <= MaxRowsPerPage; i++ {
		large.Rows = append(large.Rows, Row{Key{uint64(i + 6), 1, 1}, scope.Start, 1})
	}
	pages := map[int]Page{
		1: {Rows: []Row{first}, Next: 2},
		2: {Rows: []Row{other}, Next: 3},
		3: large,
	}
	full := Read(scope, pages, 3, nil)
	part := Read(scope, pages, 2, nil)
	if part.Reason != Pending || part.Resume == nil || !reflect.DeepEqual(part.Rows, want) {
		t.Fatalf("before oversized page: got %+v", part)
	}
	got := Read(scope, map[int]Page{3: large}, 1, part.Resume)
	if got.Reason != Bound || got.Resume != nil || !reflect.DeepEqual(got.Rows, want) {
		t.Fatalf("want only prior rows and no checkpoint, got %+v", got)
	}
	if !reflect.DeepEqual(got, full) {
		t.Fatalf("resumed %+v differs from uninterrupted %+v", got, full)
	}
}

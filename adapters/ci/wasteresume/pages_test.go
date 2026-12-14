package wasteresume

import "testing"

func TestPartialAndTerminalPages(t *testing.T) {
	for _, tc := range []struct {
		p     Page
		why   Reason
		retry bool
	}{
		{Page{}, Missing, true}, {Page{Terminal: true}, Done, false}, {Page{Next: 1}, Ambiguous, false},
		{Page{Next: 3}, Ambiguous, false}, {Page{Next: 2, Terminal: true}, Ambiguous, false},
		{Page{Rows: make([]Row, MaxRowsPerPage+1)}, Bound, false},
	} {
		got := Read(scope, map[int]Page{1: tc.p}, 1, nil)
		if got.Reason != tc.why || (got.Resume != nil) != tc.retry {
			t.Fatal(tc, got)
		}
	}
	got := Read(scope, map[int]Page{1: {Rows: []Row{first}, Next: 2}}, 2, nil)
	if got.Reason != Missing || len(got.Rows) != 1 || got.Resume == nil {
		t.Fatal(got)
	}
}
func TestConflictAndWindow(t *testing.T) {
	changed := first
	changed.Seconds++
	outside := first
	outside.At = scope.End
	for _, tc := range []struct {
		rows []Row
		why  Reason
	}{
		{[]Row{changed}, Conflict}, {[]Row{outside}, Invalid}, {[]Row{changed, outside}, Invalid}, {[]Row{outside, changed}, Invalid},
	} {
		pages := map[int]Page{1: {[]Row{first}, 2, false}, 2: {tc.rows, 0, true}}
		cp := Read(scope, pages, 1, nil).Resume
		got := Read(scope, pages, 1, cp)
		if got.Reason != tc.why || got.Resume != nil || len(got.Rows) != 0 {
			t.Fatal(got)
		}
	}
	got := Read(scope, map[int]Page{1: {Rows: []Row{changed, first}, Terminal: true}}, 1, nil)
	if got.Reason != Conflict || len(got.Rows) != 0 {
		t.Fatal(got)
	}
}
func TestPageBound(t *testing.T) {
	pages := map[int]Page{}
	for i := 1; i <= MaxPages; i++ {
		pages[i] = Page{Next: i + 1}
	}
	got := Read(scope, pages, MaxPages, nil)
	if got.Reason != Bound || got.Resume != nil {
		t.Fatal(got)
	}
	pages[MaxPages] = Page{Terminal: true}
	if got := Read(scope, pages, MaxPages, nil); got.Reason != Done {
		t.Fatal(got)
	}
}

func TestConflictQuarantinesPriorIdentity(t *testing.T) {
	prior := Row{Key{5, 1, 1}, 11, 0}
	fresh := Row{Key{6, 1, 1}, 12, 2}
	changed := first
	changed.Seconds++
	cp := Read(scope, map[int]Page{1: {Rows: []Row{first, prior}, Next: 2}}, 1, nil).Resume
	if cp == nil {
		t.Fatal("missing checkpoint")
	}
	for _, page := range [][]Row{{changed, first, fresh}, {fresh, first, changed}} {
		got := Read(scope, map[int]Page{2: {Rows: page, Terminal: true}}, 1, cp)
		if got.Reason != Conflict || got.Resume != nil || len(got.Rows) != 2 || got.Rows[0] != prior || got.Rows[1] != fresh {
			t.Fatal(got)
		}
	}
}

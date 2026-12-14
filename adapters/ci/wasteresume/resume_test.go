package wasteresume

import (
	"reflect"
	"testing"
)

var scope = Scope{Repo: 71, Traversal: 1, Start: 10, End: 20, AsOf: 25, MaxAge: 5}
var first = Row{Key{4, 1, 8}, 10, 3}

func TestRetryPreservesEveryIdentity(t *testing.T) {
	otherAttempt := Row{Key{4, 2, 8}, 19, 4}
	otherJob := Row{Key{4, 1, 9}, 11, 0}
	otherRun := Row{Key{5, 1, 8}, 12, 3}
	pages := map[int]Page{1: {[]Row{first, first}, 2, false}, 2: {[]Row{otherRun, first, otherJob, otherAttempt}, 0, true}}
	start := Read(scope, pages, 1, nil)
	if start.Reason != Pending || start.Resume == nil {
		t.Fatal(start)
	}
	want := []Row{first, otherJob, otherAttempt, otherRun}
	for i := 0; i < 2; i++ {
		got := Read(scope, pages, 1, start.Resume)
		if got.Reason != Done || got.Resume != nil || !reflect.DeepEqual(got.Rows, want) {
			t.Fatal(got)
		}
	}
	if got := Read(scope, pages, 2, nil); !reflect.DeepEqual(got.Rows, want) || got.Reason != Done {
		t.Fatal(got)
	}
}
func TestCheckpointBinding(t *testing.T) {
	cp := Read(scope, map[int]Page{1: {Next: 2}}, 1, nil).Resume
	for _, tc := range []struct {
		s   Scope
		why Reason
	}{
		{Scope{72, 1, 10, 20, 25, 5}, Foreign}, {Scope{71, 1, 9, 20, 25, 5}, Foreign}, {Scope{71, 1, 10, 21, 25, 5}, Foreign},
		{Scope{71, 1, 10, 20, 25, 6}, Foreign}, {Scope{71, 1, 10, 20, 24, 5}, Stale}, {Scope{71, 1, 10, 20, 31, 5}, Stale},
		{Scope{71, 1, 10, 20, 30, 5}, Done},
	} {
		got := Read(tc.s, map[int]Page{2: {Terminal: true}}, 1, cp)
		if got.Reason != tc.why || got.Resume != nil {
			t.Fatal(tc, got)
		}
	}
}

func TestTraversalBinding(t *testing.T) {
	cp := Read(scope, map[int]Page{1: {Rows: []Row{first}, Next: 2}}, 1, nil).Resume
	if cp == nil {
		t.Fatal("missing checkpoint")
	}
	other := scope
	other.Traversal++
	got := Read(other, map[int]Page{2: {Terminal: true}}, 1, cp)
	if got.Reason != Foreign || len(got.Rows) != 0 || got.Resume != nil {
		t.Fatal(got)
	}
	other.Traversal = 0
	if got := Read(other, map[int]Page{1: {Terminal: true}}, 1, nil); got.Reason != Invalid {
		t.Fatal(got)
	}
}

package wasteresume

import (
	"slices"
	"testing"
)

func TestReadRetriesUnresolvedNonterminalPage(t *testing.T) {
	job := Row{Key{4, 1, 9}, 11, 0}
	attempt := Row{Key{4, 2, 8}, 12, 4}
	run := Row{Key{5, 1, 8}, 13, 2}
	start := Page{Rows: []Row{first, job}, Next: 2}
	unresolvedOnly := Row{Key{6, 1, 8}, 14, 1}
	unresolved := Page{Rows: []Row{job, attempt, unresolvedOnly}}
	isUnresolvedOnly := func(r Row) bool { return r.Key == unresolvedOnly.Key }

	partial := Read(scope, map[int]Page{1: start, 2: unresolved}, 2, nil)
	if slices.ContainsFunc(partial.Rows, isUnresolvedOnly) {
		t.Fatalf("Missing exposed unresolved execution %v", unresolvedOnly.Key)
	}
	if partial.Reason != Missing || partial.Resume == nil || !slices.Equal(partial.Rows, []Row{first, job}) {
		t.Fatalf("unresolved page: got %+v, want Missing with only committed rows and a checkpoint", partial)
	}

	middle := Page{Rows: []Row{job, attempt}, Next: 3}
	end := Page{Rows: []Row{attempt, run}, Terminal: true}
	full := Read(scope, map[int]Page{1: start, 2: middle, 3: end}, 3, nil)
	want := []Row{first, job, attempt, run}
	if full.Reason != Done || full.Resume != nil || !slices.Equal(full.Rows, want) {
		t.Fatalf("uninterrupted traversal: got %+v, want Done with %v", full, want)
	}

	retry := Read(scope, map[int]Page{2: middle, 3: end}, 2, partial.Resume)
	if slices.ContainsFunc(retry.Rows, isUnresolvedOnly) {
		t.Fatalf("retry retained unresolved execution %v", unresolvedOnly.Key)
	}
	if retry.Reason != Done || retry.Resume != nil || !slices.Equal(retry.Rows, full.Rows) {
		t.Fatalf("resolved retry: got %+v, want %+v", retry, full)
	}
}

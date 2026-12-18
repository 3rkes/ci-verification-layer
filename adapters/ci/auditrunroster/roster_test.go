package auditrunroster

import (
	"slices"
	"testing"
	"time"
)

func TestRosterTerminalProof(t *testing.T) {
	start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	scope := Scope{"synthetic/example", "snapshot-a", start, start.Add(24 * time.Hour)}
	first := Page{Scope: scope, Number: 1, Next: 2, WorkflowRuns: []Run{{9, start}, {3, start}}}
	middle := Page{Scope: scope, Number: 2, Next: 3, WorkflowRuns: []Run{{3, start}, {7, start}}}
	last := Page{Scope: scope, Number: 3, Terminal: true, EarlierCovered: true, WorkflowRuns: []Run{}}
	empty := last
	empty.Number = 1
	gap, cycle, stale := first, middle, middle
	gap.Next = 3
	cycle.Next = 1
	stale.Scope.Snapshot = "snapshot-b"
	unproved, filtered, contradiction, missing := empty, empty, empty, empty
	unproved.Terminal = false
	unproved.EarlierCovered = false
	filtered.EarlierCovered = false
	contradiction.Next = 1
	missing.WorkflowRuns = nil
	earlier := empty
	earlier.WorkflowRuns = []Run{{5, start.Add(-time.Hour)}}
	earlyOverlap := middle
	earlyOverlap.WorkflowRuns = []Run{{3, start.Add(-time.Hour)}}
	prefix := []int64{9, 3}
	all := []int64{9, 3, 7}
	for _, tc := range []struct {
		name     string
		pages    []Page
		bound    int
		ids      []int64
		complete bool
	}{
		{"terminal overlap", []Page{first, middle, last}, 3, all, true},
		{"proven empty", []Page{empty}, 1, nil, true},
		{"absent", nil, 1, nil, false},
		{"absent runs", []Page{missing}, 1, nil, false},
		{"missing terminal", []Page{first, middle}, 3, all, false},
		{"missing middle", []Page{first, last}, 3, prefix, false},
		{"skip link", []Page{gap, last}, 3, prefix, false},
		{"cycle", []Page{first, cycle, last}, 3, all, false},
		{"stale scope", []Page{first, stale, last}, 3, prefix, false},
		{"exhausted", []Page{first, middle, last}, 2, all, false},
		{"no budget", []Page{empty}, 0, nil, false},
		{"no explicit proof", []Page{unproved}, 1, nil, false},
		{"terminal with next", []Page{contradiction}, 1, nil, false},
		{"premature terminal", []Page{empty, middle}, 1, nil, false},
		{"unresolved earlier coverage", []Page{filtered}, 1, nil, false},
		{"possible retry", []Page{earlier}, 1, []int64{5}, false},
		{"earlier overlap", []Page{first, earlyOverlap, last}, 3, prefix, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := ReadRoster(scope, tc.pages, tc.bound)
			if got.Complete != tc.complete || !slices.Equal(got.IDs, tc.ids) {
				t.Fatalf("got %+v, want IDs %v complete %t", got, tc.ids, tc.complete)
			}
		})
	}
}

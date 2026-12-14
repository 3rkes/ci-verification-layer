package wasterscope_test

import (
	"slices"
	"testing"

	w "ci-verification-layer/adapters/ci/wasterscope"
)

func TestSyntheticScope(t *testing.T) {
	a := w.Occurrence{RunID: 1, JobID: 1}
	b := w.Occurrence{RunID: 2, JobID: 2}
	old := w.Page{RepositoryID: 1, Alias: "a", Jobs: []w.Occurrence{a}}
	rename := w.Page{RepositoryID: 1, Alias: "b", Jobs: []w.Occurrence{a, b}}
	reused := w.Page{RepositoryID: 2, Alias: "a", Jobs: []w.Occurrence{b, {RunID: 3, JobID: 3}}}
	for _, tc := range []struct {
		name         string
		id           uint64
		pages        []w.Page
		end, partial bool
		want         []w.Occurrence
	}{
		{"same ID across rename", 1, []w.Page{old, rename}, true, false, []w.Occurrence{a, b}},
		{"old alias reused", 1, []w.Page{old, rename, reused}, true, true, []w.Occurrence{a, b}},
		{"foreign page before rename", 1, []w.Page{old, reused, rename}, true, true, []w.Occurrence{a, b}},
		{"missing subject", 1, []w.Page{old, {Alias: "a", Jobs: []w.Occurrence{b}}}, true, true, []w.Occurrence{a}},
		{"missing target", 0, []w.Page{{Alias: "a", Jobs: []w.Occurrence{a}}}, true, true, nil},
		{"missing occurrence identity", 1, []w.Page{{RepositoryID: 1, Jobs: []w.Occurrence{a, {JobID: 2}, {RunID: 3}}}}, true, true, []w.Occurrence{a}},
		{"unfinished", 1, []w.Page{old}, false, true, []w.Occurrence{a}},
		{"confirmed empty", 1, []w.Page{{RepositoryID: 1}}, true, false, nil},
		{"no subject evidence", 1, nil, true, true, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := w.Summarize(tc.id, tc.pages, tc.end)
			if !got.Synthetic || got.Partial != tc.partial || !slices.Equal(got.Observed, tc.want) {
				t.Fatalf("unexpected report %+v", got)
			}
			if tc.partial != (got.TotalJobs == nil) {
				t.Fatalf("unexpected total availability for %+v", got)
			}
			if got.TotalJobs != nil && *got.TotalJobs != len(tc.want) {
				t.Fatalf("total = %d, want %d", *got.TotalJobs, len(tc.want))
			}
		})
	}
}

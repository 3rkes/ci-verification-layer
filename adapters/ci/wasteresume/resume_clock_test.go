package wasteresume

import (
	"slices"
	"testing"
)

func TestCheckpointClock(t *testing.T) {
	second := Row{Key{4, 2, 8}, 11, 4}
	third := Row{Key{4, 3, 8}, 12, 5}
	remaining := map[int]Page{
		2: {Rows: []Row{second}, Next: 3},
		3: {Rows: []Row{third, first, first}, Terminal: true},
	}
	start := Read(scope, map[int]Page{1: {Rows: []Row{third}, Next: 2}}, 1, nil)
	if start.Reason != Pending || start.Resume == nil {
		t.Fatal(start)
	}

	for _, tc := range []struct {
		name   string
		pages  map[int]Page
		why    Reason
		rows   []Row
		budget int
	}{
		{"budget", remaining, Pending, []Row{second, third}, 1},
		{"missing", nil, Missing, []Row{third}, 2},
		{"no continuation", map[int]Page{2: {Rows: []Row{second}}}, Missing, []Row{third}, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := scope
			s.AsOf = 29
			child := Read(s, tc.pages, 1, start.Resume)
			if child.Reason != tc.why || child.Resume == nil || !slices.Equal(child.Rows, tc.rows) {
				t.Fatal(child)
			}

			want := []Row{first, second, third}
			for _, retry := range []struct {
				at   int64
				why  Reason
				rows []Row
			}{
				{26, Stale, nil},
				{29, Done, want},
				{30, Done, want},
				{31, Stale, nil},
			} {
				s.AsOf = retry.at
				got := Read(s, remaining, tc.budget, child.Resume)
				if got.Reason != retry.why || got.Resume != nil || !slices.Equal(got.Rows, retry.rows) {
					t.Errorf("at %d: got %+v, want %s %v", retry.at, got, retry.why, retry.rows)
				}
			}

			s.AsOf = 26
			s.Traversal++
			if got := Read(s, remaining, tc.budget, child.Resume); got.Reason != Foreign || len(got.Rows) != 0 || got.Resume != nil {
				t.Errorf("foreign retry: %+v", got)
			}

			s = scope
			s.AsOf = 26
			branch := Read(s, remaining, 1, start.Resume)
			if branch.Reason != Pending || branch.Resume == nil || !slices.Equal(branch.Rows, []Row{second, third}) {
				t.Errorf("parent retry: %+v", branch)
			}
		})
	}
}

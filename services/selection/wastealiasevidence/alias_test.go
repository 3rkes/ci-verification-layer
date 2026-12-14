package wastealiasevidence

import (
	"maps"
	"testing"
)

type alias struct {
	revision, previous, current string
}

type observation struct {
	occurrence, observedID, display string
	ticks                           int
}

type totals struct {
	byID       map[string]int
	unassigned int
}

// All observations in a batch belong to revision. Occurrence IDs identify
// separate executions, including deliveries made under different test IDs.
func attribute(revision string, known map[string]bool, aliases []alias, rows []observation) totals {
	targets := map[string]map[string]bool{}
	sources := map[string]map[string]bool{}
	for _, a := range aliases {
		if a.revision != revision {
			continue
		}
		if targets[a.previous] == nil {
			targets[a.previous] = map[string]bool{}
		}
		if sources[a.current] == nil {
			sources[a.current] = map[string]bool{}
		}
		targets[a.previous][a.current] = true
		sources[a.current][a.previous] = true
	}

	out := totals{byID: map[string]int{}}
	type key struct{ occurrence, stableID string }
	seen := map[key]bool{}
	for _, row := range rows {
		id := row.observedID
		if !known[id] && len(targets[id]) == 1 {
			for target := range targets[id] {
				if len(sources[target]) == 1 && known[target] {
					id = target
				}
			}
		}
		k := key{row.occurrence, id}
		if seen[k] {
			continue
		}
		seen[k] = true
		if known[id] {
			out.byID[id] += row.ticks
		} else {
			out.unassigned += row.ticks
		}
	}
	return out
}

func TestSameRevisionTestAliases(t *testing.T) {
	const rev = "synthetic-revision-A"
	rename := alias{rev, "old", "new"}
	known := map[string]bool{"new": true, "left": true, "right": true}
	for _, tc := range []struct {
		name                string
		aliases             []alias
		extra               []observation
		renamed, unassigned int
	}{
		{"duplicate_valid_rename", []alias{rename, rename}, []observation{{"run-1", "new", "after", 11}}, 11, 0},
		{"missing_alias", nil, nil, 0, 11},
		{"wrong_revision", []alias{{"synthetic-revision-B", "old", "new"}}, nil, 0, 11},
		{"many_to_one", []alias{rename, {rev, "other-old", "new"}}, []observation{{"run-2", "other-old", "before", 13}}, 0, 24},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows := []observation{
				{"run-1", "old", "before", 11},
				{"run-1", "left", "same display", 5},
				{"run-1", "right", "same display", 7},
			}
			got := attribute(rev, known, tc.aliases, append(rows, tc.extra...))
			want := map[string]int{"left": 5, "right": 7}
			if tc.renamed != 0 {
				want["new"] = tc.renamed
			}
			if !maps.Equal(got.byID, want) || got.unassigned != tc.unassigned {
				t.Fatalf("attributed %v, unassigned %d; want %v, %d", got.byID, got.unassigned, want, tc.unassigned)
			}
		})
	}
}

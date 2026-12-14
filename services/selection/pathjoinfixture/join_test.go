// Package pathjoinfixture exercises synthetic candidate evidence without calling the selector.
package pathjoinfixture

import (
	"reflect"
	"testing"
)

type pathID string
type coverage struct {
	id   pathID
	test string
}
type match struct {
	path string
	test string
}
type evidence struct {
	fullSuite bool
	matches   []match
}

// A rename contributes both its before and after paths in diff order.
func join(paths []string, approved map[string][]pathID, rows []coverage) evidence {
	fallback := evidence{fullSuite: true}
	if len(paths) == 0 {
		return fallback
	}
	var result evidence
	for _, path := range paths {
		ids := approved[path]
		if path == "" || len(ids) != 1 || ids[0] == "" {
			return fallback
		}
		start := len(result.matches)
		for _, row := range rows {
			if row.id == ids[0] {
				if row.test == "" {
					return fallback
				}
				result.matches = append(result.matches, match{path, row.test})
			}
		}
		if len(result.matches) == start {
			return fallback
		}
	}
	return result
}

func TestChangedPathJoin(t *testing.T) {
	const old = "fixture/old/item.go"
	const current = "fixture/new/item.go"
	const other = "fixture/other/item.go"
	approved := map[string][]pathID{
		old: {"p1"}, current: {"p2"}, other: {"p3"},
		"ambiguous": {"p1", "p2"}, "empty-id": {""},
	}
	rows := []coverage{{"p3", "Other"}, {"p1", "Old"}, {"p2", "New"}, {"p2", "Shared"}}
	full := evidence{fullSuite: true}
	for _, tc := range []struct {
		name  string
		paths []string
		rows  []coverage
		want  evidence
	}{
		{"exact_path_only", []string{old}, rows, evidence{matches: []match{{old, "Old"}}}},
		{"rename_both_paths", []string{old, current}, rows, evidence{matches: []match{{old, "Old"}, {current, "New"}, {current, "Shared"}}}},
		{"missing_before", []string{"missing", current}, rows, full},
		{"ambiguous_after", []string{old, "ambiguous"}, rows, full},
		{"unrelated_same_basename", []string{current}, rows[:1], full},
		{"unmapped_same_basename", []string{"fixture/item.go"}, rows, full},
		{"empty_change", nil, rows, full},
		{"empty_identity", []string{"empty-id"}, []coverage{{"", "Other"}}, full},
		{"missing_test_identity", []string{old}, []coverage{{"p1", ""}}, full},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := join(tc.paths, approved, tc.rows); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("join(%q) = %#v, want %#v", tc.paths, got, tc.want)
			}
		})
	}
}

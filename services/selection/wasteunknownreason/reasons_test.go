package wasteunknownreason

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

type occurrence struct {
	id      string
	attempt int
}
type delivery struct {
	key                   occurrence
	binding, path, reason string
}

func counts(rows []delivery) map[string]int {
	groups := make(map[occurrence][]delivery)
	for _, row := range rows {
		groups[row.key] = append(groups[row.key], row)
	}
	result := make(map[string]int)
	for _, group := range groups {
		result[primary(group)]++
	}
	return result
}

func primary(group []delivery) string {
	conflict, missing := false, false
	for _, row := range group {
		if row.binding != "" && row.binding != "local" {
			return "foreign_binding"
		}
		conflict = conflict || row != group[0] || row.reason == "conflict"
		missing = missing || row.binding == "" || row.reason == "" || row.reason == "missing"
	}
	if conflict {
		return "conflict"
	}
	if missing {
		return "missing"
	}
	return "unsupported"
}

func TestBoundedUnassignedReasons(t *testing.T) {
	const id = "ID-MARKER"
	const path = "PATH-MARKER/private"
	const arbitrary = "REASON-MARKER"
	first := delivery{occurrence{id, 1}, "local", path, "missing"}
	retry := first
	retry.key.attempt++
	other := first
	other.reason = arbitrary
	foreign := first
	foreign.binding = "foreign"
	absent := other
	absent.binding = ""
	foreignOnly := foreign
	foreignOnly.key.id += "-b"
	unsupported := other
	unsupported.key.id += "-c"
	original := first
	original.key.id += "-d"
	changed := original
	changed.path += "-changed"
	for _, tc := range []struct {
		name string
		rows []delivery
		want string
	}{
		{"empty", nil, `{}`},
		{"redelivery and retry", []delivery{first, first, retry}, `{"missing":2}`},
		{"absent binding", []delivery{absent}, `{"missing":1}`},
		{"conflict before missing", []delivery{first, other}, `{"conflict":1}`},
		{"foreign before conflict", []delivery{first, other, foreign}, `{"foreign_binding":1}`},
		{"five synthetic occurrences", []delivery{first, first, retry, foreignOnly, unsupported, original, changed}, `{"conflict":1,"foreign_binding":1,"missing":2,"unsupported":1}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reversed := slices.Clone(tc.rows)
			slices.Reverse(reversed)
			for _, rows := range [][]delivery{tc.rows, reversed, slices.Concat(reversed, tc.rows)} {
				out, err := json.Marshal(counts(rows))
				if err != nil {
					t.Fatal(err)
				}
				if string(out) != tc.want {
					t.Errorf("got %s, want %s", out, tc.want)
				}
				for _, marker := range []string{id, path, arbitrary} {
					if strings.Contains(string(out), marker) {
						t.Error("synthetic input marker leaked")
					}
				}
			}
		})
	}
}

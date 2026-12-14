package wasteopportunityguard

import (
	"reflect"
	"testing"
)

// An occurrence is preclassified historical work in this synthetic report.
type occurrence struct {
	id, change, relationship string
	verifiedObserved         bool
}

func bucket(row occurrence) string {
	if row.verifiedObserved {
		return "observed"
	}
	switch row.change {
	case "config", "lockfile", "ci":
		return "ineligible"
	case "ordinary":
		if row.relationship == "proved disjoint" {
			return "candidate"
		}
	}
	return "unknown"
}

func TestSafetySensitiveWasteCandidates(t *testing.T) {
	rows := []occurrence{
		{"run1/testA", "ordinary", "proved disjoint", false},
		{"run2/testA", "config", "proved disjoint", false},
		{"run3/testA", "lockfile", "proved disjoint", false},
		{"run4/testA", "ci", "proved disjoint", false},
		{"run5/testA", "ambiguous", "proved disjoint", false},
		{"run6/testA", "incomplete", "proved disjoint", false},
		{"run7/testA", "ordinary", "", false},
		{"run8/testA", "config", "proved disjoint", true},
		{"run9/testA", "ordinary", "proved disjoint", true},
	}
	want := map[string][]string{
		"candidate":  {"run1/testA"},
		"ineligible": {"run2/testA", "run3/testA", "run4/testA"},
		"unknown":    {"run5/testA", "run6/testA", "run7/testA"},
		"observed":   {"run8/testA", "run9/testA"},
	}
	got := make(map[string][]string)
	counts := make(map[string]int)
	for _, row := range rows {
		group := bucket(row)
		got[group] = append(got[group], row.id)
		counts[group]++
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("synthetic occurrences = %v, want %v", got, want)
	}
	wantCounts := map[string]int{"candidate": 1, "ineligible": 3, "unknown": 3, "observed": 2}
	if !reflect.DeepEqual(counts, wantCounts) {
		t.Errorf("synthetic counts = %v, want %v", counts, wantCounts)
	}
}

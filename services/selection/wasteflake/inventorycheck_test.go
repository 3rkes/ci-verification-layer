package wasteflake

import (
	"reflect"
	"slices"
	"testing"
)

func TestCheckInventory(t *testing.T) {
	one := Key{Repo: "synthetic", HeadSHA: "head", Runner: "go", RunID: "run", RunAttemptID: "job", TestID: "case", TestAttempt: 1}
	two, three := one, one
	two.TestAttempt, three.TestAttempt = 2, 3
	ms := int64(7)
	a := Observation{Key: one, Result: "pass", DurationMS: &ms, Coverage: []string{"fixture"}}
	b := Observation{Key: two}
	conflict := a
	conflict.Result = "fail"
	missing := Observation{}
	for _, tc := range []struct {
		name   string
		roster []Key
		events []Observation
		want   InventoryCheck
	}{
		{"equal_counts_wrong_keys", []Key{one, three}, []Observation{a, a, b}, InventoryCheck{Available: true, Matched: 1, Absent: 1, Unexpected: 1}},
		{"no_inferred_attempt", []Key{one, three}, []Observation{a, {Key: three}}, InventoryCheck{Available: true, Matched: 2}},
		{"conflict_present", []Key{one}, []Observation{a, conflict, a}, InventoryCheck{Available: true, Conflicted: 1}},
		{"untimed_present", []Key{two}, []Observation{b}, InventoryCheck{Available: true, Matched: 1}},
		{"missing_identity_deliveries", []Key{one}, []Observation{missing, missing}, InventoryCheck{Available: true, Absent: 1, Unidentified: 2}},
		{"unavailable", nil, []Observation{a, missing}, InventoryCheck{Unidentified: 1}},
		{"explicit_empty", []Key{}, []Observation{a, conflict, b, missing}, InventoryCheck{Available: true, Unexpected: 2, Unidentified: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			events, roster := slices.Clone(tc.events), slices.Clone(tc.roster)
			for range 2 {
				report := Attribute(events, nil)
				before := Attribute(events, nil)
				keys := slices.Clone(roster)
				got, err := CheckInventory(report, roster)
				if err != nil || got != tc.want {
					t.Fatalf("got %+v, want %+v (error: %t)", got, tc.want, err != nil)
				}
				if !reflect.DeepEqual(before, report) || !reflect.DeepEqual(keys, roster) {
					t.Fatal("input changed")
				}
				slices.Reverse(events)
				slices.Reverse(roster)
			}
		})
	}
}

func TestCheckInventoryRejectsInvalidRoster(t *testing.T) {
	valid := Key{"private-repo", "private-head", "private-runner", "private-run", "private-job", "private-test", 1}
	report := Attribute([]Observation{{Key: valid}}, nil)
	for _, name := range []string{"repo", "head", "runner", "run", "job", "test", "zero", "negative", "duplicate"} {
		t.Run(name, func(t *testing.T) {
			k := valid
			want := "invalid roster key"
			switch name {
			case "repo":
				k.Repo = ""
			case "head":
				k.HeadSHA = ""
			case "runner":
				k.Runner = ""
			case "run":
				k.RunID = ""
			case "job":
				k.RunAttemptID = ""
			case "test":
				k.TestID = ""
			case "zero":
				k.TestAttempt = 0
			case "negative":
				k.TestAttempt = -1
			case "duplicate":
				want = "duplicate roster key"
			}
			got, err := CheckInventory(report, []Key{valid, k})
			if err == nil || err.Error() != want || got != (InventoryCheck{}) {
				t.Fatal("expected a generic error and no partial counts")
			}
		})
	}
}

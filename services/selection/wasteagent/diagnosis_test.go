package wasteagent

import (
	"slices"
	"testing"
)

func TestDiagnose(t *testing.T) {
	for _, tc := range []struct {
		name    string
		records []string
		want    Diagnosis
	}{
		{"absent", nil, Diagnosis{Category: "unknown", NoRecords: true}},
		{"empty", []string{}, Diagnosis{Category: "unknown", NoRecords: true}},
		{"unanimous human", []string{"human", "human"}, Diagnosis{Category: "human"}},
		{"unanimous agent", []string{"agent", "agent"}, Diagnosis{Category: "agent"}},
		{"invalid only", []string{"fixture-id", ""}, Diagnosis{Category: "unknown", UnsupportedToken: true}},
		{"partial", []string{"agent", "Human"}, Diagnosis{Category: "unknown", UnsupportedToken: true}},
		{"mixed", []string{"human", "agent"}, Diagnosis{Category: "unknown", MixedCategories: true}},
		{"mixed plus invalid", []string{"fixture-id", "agent", "human"}, Diagnosis{Category: "unknown", UnsupportedToken: true, MixedCategories: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			check := func(records []string) {
				t.Helper()
				before := slices.Clone(records)
				if got := Diagnose(records); got != tc.want {
					t.Fatalf("got %+v, want %+v", got, tc.want)
				}
				if !slices.Equal(records, before) {
					t.Fatal("Diagnose modified records")
				}
			}
			check(tc.records)
			// Rotations and reversals cover all permutations of up to three records.
			for i := range tc.records {
				rotated := slices.Concat(tc.records[i:], tc.records[:i])
				check(rotated)
				check(append(rotated, rotated[0]))
				slices.Reverse(rotated)
				check(rotated)
			}
		})
	}
}

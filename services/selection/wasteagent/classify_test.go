package wasteagent

import "testing"

func TestSyntheticProvenance(t *testing.T) {
	type syntheticChange struct {
		author, message string
		records         []string
	}
	for _, tc := range []struct {
		name    string
		records []string
		want    string
	}{
		{"agent", []string{"agent"}, "agent"},
		{"human", []string{"human"}, "human"},
		{"absent", nil, "unknown"},
		{"duplicate", []string{"agent", "agent"}, "agent"},
		{"conflict", []string{"agent", "human"}, "unknown"},
		{"reversed conflict", []string{"human", "agent"}, "unknown"},
		{"mixed", []string{"mixed"}, "unknown"},
		{"partial", []string{"human", ""}, "unknown"},
		{"unknown among agents", []string{"unknown", "agent"}, "unknown"},
		{"unexpected value", []string{"synthetic-identity"}, "unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			change := syntheticChange{"fixture-author", "fixture change", tc.records}
			if Classify(change.records) != tc.want {
				t.Fatalf("expected category %q", tc.want)
			}
		})
	}
}

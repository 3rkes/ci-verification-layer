package wastedependencyunknown

import "testing"

type observation struct {
	read    string
	seconds int
}

type lineage struct {
	revision, output, input string
}

type result struct {
	category, reason string
}

func classify(row observation, tested, changed string, records []lineage) result {
	for _, record := range records {
		if record.revision == tested && record.output == row.read {
			// Each fictional record is the complete lineage for a single-input output.
			if record.input == changed {
				return result{category: "impacted"}
			}
			return result{category: "unrelated"}
		}
	}
	return result{"unknown", "unresolved generated input"}
}

func TestGeneratedInputImpact(t *testing.T) {
	const tested = "fictional-head"
	const changed = "inputs/amber"
	rows := []observation{{"generated/one", 9}, {"generated/two", 6}, {"generated/three", 4}}
	wantRows := []result{{"unknown", "unresolved generated input"}, {category: "impacted"}, {category: "unrelated"}}
	for _, scenario := range []struct {
		name  string
		extra []lineage
	}{
		{name: "missing"},
		{"stale_changed", []lineage{{"fictional-parent", "generated/one", changed}}},
		{"stale_unrelated", []lineage{{"fictional-parent", "generated/one", "inputs/blue"}}},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			records := append([]lineage{{tested, "generated/two", changed}, {tested, "generated/three", "inputs/blue"}}, scenario.extra...)
			var observed int
			totals := map[string]int{}
			for i, row := range rows {
				observed += row.seconds
				got := classify(row, tested, changed, records)
				if got != wantRows[i] {
					t.Errorf("row %d: got %+v, want %+v", i, got, wantRows[i])
				}
				totals[got.category] += row.seconds
			}
			if observed != 19 || totals["unknown"] != 9 || totals["impacted"] != 6 || totals["unrelated"] != 4 {
				t.Fatalf("observed %d seconds, classified %v", observed, totals)
			}
		})
	}
}

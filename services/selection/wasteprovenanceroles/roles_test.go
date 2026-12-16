// From services/selection: go test -count=1 -v -run '^TestProvenanceRoles$' ./wasteprovenanceroles
// Synthetic provenance alone drives wasteagent.Classify. Workflow actors are independent.
package wasteprovenanceroles

import (
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/wasteagent"
)

func TestProvenanceRoles(t *testing.T) {
	type change struct {
		records               []string
		trigger, rerun, merge int // opaque synthetic actor IDs
	}
	type counts struct {
		Human, Agent, Unknown, Total int
	}
	input := [3]change{
		{[]string{"human", "human"}, 1, 2, 3},
		{[]string{"agent", "agent"}, 1, 2, 3},
		{[]string{"human", "agent"}, 1, 2, 3},
	}
	check := func(changes [3]change, want counts) {
		t.Helper()
		var got counts
		for _, c := range changes {
			got.Total++
			switch wasteagent.Classify(c.records) {
			case "human":
				got.Human++
			case "agent":
				got.Agent++
			case "unknown":
				got.Unknown++
			}
		}
		if got != want {
			t.Errorf("aggregate counts = %+v, want %+v", got, want)
		}
	}

	want := counts{Human: 1, Agent: 1, Unknown: 1, Total: 3}
	check(input, want)
	// Vary each operator independently, including combinations where one
	// actor performs multiple roles. Keep the other two changes fixed.
	for i := range input {
		for trigger := 1; trigger <= 3; trigger++ {
			for rerun := 1; rerun <= 3; rerun++ {
				for merge := 1; merge <= 3; merge++ {
					changes := input
					changes[i].trigger = trigger
					changes[i].rerun = rerun
					changes[i].merge = merge
					check(changes, want)
				}
			}
		}
	}

	// Positive control: resolving conflicting provenance alone must move a count.
	input[2].records = []string{"agent", "agent"}
	check(input, counts{Human: 1, Agent: 2, Total: 3})
}

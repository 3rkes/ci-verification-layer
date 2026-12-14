package wastechangeunits

import "testing"

type change struct {
	resolved bool
	members  []string
}

type counts struct {
	unit                                string
	total, agent, human, mixed, unknown int
}

func (c *counts) add(provenance string) {
	c.total++
	switch provenance {
	case "agent":
		c.agent++
	case "human":
		c.human++
	case "mixed":
		c.mixed++
	default:
		c.unknown++
	}
}

func (c change) provenance(observed map[string]string) string {
	if !c.resolved || len(c.members) == 0 {
		return "unknown"
	}
	var agent, human bool
	for _, id := range c.members {
		switch observed[id] {
		case "agent":
			agent = true
		case "human":
			human = true
		default:
			return "unknown"
		}
	}
	switch {
	case agent && human:
		return "mixed"
	case agent:
		return "agent"
	default:
		return "human"
	}
}

func summarize(commits []string, changes []change, observed map[string]string) [2]counts {
	byCommit := counts{unit: "commit"}
	for _, id := range commits {
		byCommit.add(observed[id])
	}
	byChange := counts{unit: "change"}
	for _, c := range changes {
		byChange.add(c.provenance(observed))
	}
	return [2]counts{byCommit, byChange}
}

func TestCommitVsChangeProvenance(t *testing.T) {
	commits := []string{"a", "b", "c", "d"}
	observed := map[string]string{"a": "agent", "b": "agent", "c": "agent", "d": "human"}
	for _, tc := range []struct {
		name    string
		changes []change
		want    counts
	}{
		{"separate units", []change{{true, []string{"a", "b", "c"}}, {true, []string{"d"}}}, counts{unit: "change", total: 2, agent: 1, human: 1}},
		{"mixed", []change{{true, []string{"a", "d"}}}, counts{unit: "change", total: 1, mixed: 1}},
		{"unresolved squash", []change{{false, []string{"a", "b"}}}, counts{unit: "change", total: 1, unknown: 1}},
		{"missing source observation", []change{{true, []string{"a", "unobserved"}}}, counts{unit: "change", total: 1, unknown: 1}},
		{"agent human and unobserved source", []change{{true, []string{"a", "d", "unobserved"}}}, counts{unit: "change", total: 1, unknown: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := [2]counts{{unit: "commit", total: 4, agent: 3, human: 1}, tc.want}
			if got := summarize(commits, tc.changes, observed); got != want {
				t.Fatalf("got %+v, want %+v", got, want)
			}
		})
	}
}

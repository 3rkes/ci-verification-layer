package wasteprovenancejoin

import "testing"

type record struct {
	commit int
	source string
}

type buckets struct {
	human, agent, mixed, unknown int
}

func classify(cohort []int, evidence []record) buckets {
	if len(cohort) == 0 {
		return buckets{unknown: 1}
	}
	var human, agent bool
	for _, commit := range cohort {
		var source string
		for _, row := range evidence {
			if row.commit != commit {
				continue
			}
			if row.source != "human" && row.source != "agent" || source != "" && source != row.source {
				return buckets{unknown: 1}
			}
			source = row.source
		}
		switch source {
		case "human":
			human = true
		case "agent":
			agent = true
		default:
			return buckets{unknown: 1}
		}
	}
	switch {
	case human && agent:
		return buckets{mixed: 1}
	case human:
		return buckets{human: 1}
	default:
		return buckets{agent: 1}
	}
}

func TestSyntheticCommitProvenance(t *testing.T) {
	cohort := []int{1, 2}
	for _, tc := range []struct {
		name string
		rows []record
		want buckets
	}{
		{"all human", []record{{1, "human"}, {2, "human"}}, buckets{human: 1}},
		{"all agent", []record{{1, "agent"}, {2, "agent"}}, buckets{agent: 1}},
		{"mixed", []record{{2, "agent"}, {1, "human"}}, buckets{mixed: 1}},
		{"repeated evidence", []record{{1, "human"}, {2, "agent"}, {1, "human"}}, buckets{mixed: 1}},
		{"absent evidence", nil, buckets{unknown: 1}},
		{"omitted", []record{{1, "agent"}}, buckets{unknown: 1}},
		{"foreign substitute", []record{{1, "human"}, {3, "agent"}}, buckets{unknown: 1}},
		{"foreign only", []record{{3, "agent"}, {4, "human"}}, buckets{unknown: 1}},
		{"contradiction", []record{{1, "human"}, {2, "agent"}, {1, "agent"}}, buckets{unknown: 1}},
		{"unrecognized source", []record{{1, "other"}, {2, "agent"}}, buckets{unknown: 1}},
		{"foreign outside complete cohort", []record{{1, "agent"}, {2, "agent"}, {3, "human"}}, buckets{agent: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := classify(cohort, tc.rows); got != tc.want {
				t.Fatalf("aggregate buckets %+v, want %+v", got, tc.want)
			}
		})
	}
}

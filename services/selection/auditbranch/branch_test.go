package auditbranch

import "testing"

func TestBranchRuleBoundaries(t *testing.T) {
	clue := Result{RuleCode: "synthetic-agent-v1", Status: "clue-only"}
	unknown := Result{Status: "unknown"}
	for _, tc := range []struct {
		name   string
		branch string
		want   Result
	}{
		{"mixed", "synthetic-agent/a9z", clue},
		{"single digit", "synthetic-agent/0", clue},
		{"single letter", "synthetic-agent/z", clue},
		{"absent", "", unknown},
		{"embedded", "prefix/synthetic-agent/a", unknown},
		{"empty tail", "synthetic-agent/", unknown},
		{"extra segment", "synthetic-agent/a/b", unknown},
		{"prefix case", "Synthetic-agent/a", unknown},
		{"tail case", "synthetic-agent/A", unknown},
		{"punctuation", "synthetic-agent/a-b", unknown},
		{"non ASCII", "synthetic-agent/é", unknown},
		{"trailing newline", "synthetic-agent/a\n", unknown},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if Match(tc.branch) != tc.want {
				t.Fatal("unexpected rule code or evidence status")
			}
		})
	}
}

package auditprjoin_test

import (
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/3rkes/ci-verification-layer/services/selection/auditprjoin"
)

func TestExactExecutionJoin(t *testing.T) {
	base := auditprjoin.Execution{Repository: "repo-a", Run: "run-a", Attempt: 1, JobID: "job-a"}
	retry, sibling, run, repo, incomplete := base, base, base, base, base
	retry.Attempt = 2
	sibling.JobID = "job-b"
	run.Run = "run-b"
	repo.Repository = "repo-b"
	incomplete.JobID = ""
	delivery := func(key auditprjoin.Execution, links ...string) auditprjoin.Delivery {
		return auditprjoin.Delivery{Execution: key, PRLinks: links, DisplayName: "build", Duration: time.Minute}
	}
	first := delivery(base, "pr-a")
	for _, tc := range []struct {
		name  string
		input []auditprjoin.Delivery
		want  map[auditprjoin.Execution]string
	}{
		{"equal names and durations", []auditprjoin.Delivery{
			first, first, delivery(retry, "pr-a"), delivery(sibling, "pr-b"), delivery(run, "pr-c"), delivery(repo, "pr-d"),
		}, map[auditprjoin.Execution]string{base: "pr-a", retry: "pr-a", sibling: "pr-b", run: "pr-c", repo: "pr-d"}},
		{"missing and ambiguous", []auditprjoin.Delivery{
			delivery(base), delivery(sibling, "pr-a", "pr-b"), delivery(run, ""), delivery(repo, "pr-d", "pr-d"), delivery(incomplete, "pr-a"),
		}, map[auditprjoin.Execution]string{base: "", sibling: "", run: "", repo: "pr-d", incomplete: ""}},
		{"conflict survives redelivery", []auditprjoin.Delivery{first, delivery(base, "pr-b"), first, delivery(retry, "pr-a")}, map[auditprjoin.Execution]string{base: "", retry: "pr-a"}},
		{"missing on one delivery", []auditprjoin.Delivery{first, delivery(base)}, map[auditprjoin.Execution]string{base: ""}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for range 2 {
				if got := auditprjoin.Join(tc.input); !maps.Equal(got, tc.want) {
					t.Fatalf("Join(%v) = %v, want %v", tc.input, got, tc.want)
				}
				slices.Reverse(tc.input)
			}
		})
	}
}

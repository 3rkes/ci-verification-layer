package wastehistoryfetch_test

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

func TestReaderEnforcesExactPageByteLimit(t *testing.T) {
	start := from.Format(time.RFC3339)
	parent := run{ID: 1, Attempts: 1, Workflow: "wf", Created: start}
	firstJob, secondJob := item("1", start), item("2", start)
	firstJob.End = from.Add(time.Minute).Format(time.RFC3339)
	secondJob.End = firstJob.End
	secondPage := pg(1, 1, 2, true, []history.Job{secondJob})
	want := []history.Observation{
		{Repo: repo, Workflow: parent.Workflow, Key: history.Key{Run: 1, Attempt: 1, Job: 1}, Job: firstJob},
		{Repo: repo, Workflow: parent.Workflow, Key: history.Key{Run: 1, Attempt: 1, Job: 2}, Job: secondJob},
	}

	for _, tc := range []struct {
		name     string
		size     int
		complete bool
		reason   string
		records  int
	}{
		{"65536_bytes", 65536, true, "", 2},
		{"65537_bytes", 65537, false, "unavailable", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			page := secondPage
			page.body += strings.Repeat(" ", tc.size-len(page.body))
			pages := transport{
				root + "?page=1":                   pg(0, 0, 1, true, []run{parent}),
				first:                              pg(1, 1, 1, false, []history.Job{firstJob}),
				root + "/1/attempts/1/jobs?page=2": page,
			}
			budget := history.Budget{Requests: 10, Pages: 5, Elapsed: time.Minute}
			got := history.ListJobAttempts(context.Background(), window, pages, true, budget)
			if got.Calls != 3 || got.Complete != tc.complete || got.Reason != tc.reason || !slices.Equal(got.Records, want[:tc.records]) {
				t.Fatalf("got %+v, want 3 calls, complete=%t, reason=%q, records=%+v", got, tc.complete, tc.reason, want[:tc.records])
			}
		})
	}
}

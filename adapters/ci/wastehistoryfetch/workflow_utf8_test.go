package wastehistoryfetch_test

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

func TestWorkflowUTF8(t *testing.T) {
	const page = root + "?page=1"
	const label = "検証 🚀 �"
	created := from.Format(time.RFC3339)
	job := item("7", created)
	sibling := run{1, 1, label, created}
	want := history.Observation{Repo: repo, Workflow: label, Key: history.Key{Run: 1, Attempt: 1, Job: 7}, Job: job}

	for _, tc := range []struct {
		name, reason string
		rows         []run
	}{
		{"valid Unicode including replacement character", "", []run{sibling}},
		{"invalid bytes around valid sibling", "malformed", []run{
			{2, 1, "private-A", created}, sibling, {3, 1, "private-B", created},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := pg(0, 0, 1, true, tc.rows)
			// Inject after marshaling so the encoder cannot repair the fixture.
			p.body = strings.NewReplacer("private-A", "private-\xff", "private-B", "private-\xfe").Replace(p.body)
			tr := &runConflictTransport{transport: transport{
				page:  p,
				first: pg(1, 1, 1, true, []history.Job{job}),
			}}
			got := history.ListJobAttempts(context.Background(), window, tr, true, limits)
			if got.Calls != 2 || !slices.Equal(tr.requests, []string{page, first}) {
				t.Errorf("expected only the run page and valid sibling jobs, got %d calls", got.Calls)
			}
			if got.Complete != (tc.reason == "") || got.Reason != tc.reason {
				t.Errorf("unexpected completion or diagnostic, want reason %q", tc.reason)
			}
			if !slices.Equal(got.Records, []history.Observation{want}) {
				t.Error("expected exactly the unchanged Unicode sibling observation")
			}
		})
	}
}

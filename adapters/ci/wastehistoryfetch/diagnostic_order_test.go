package wastehistoryfetch_test

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

func TestDiagnosticOrderAfterDeduplication(t *testing.T) {
	start := from.Format(time.RFC3339)
	end := from.Add(time.Minute).Format(time.RFC3339)
	measured := item("11", start)
	measured.End = end

	for _, tc := range []struct {
		missing, reversed int
		reason            string
	}{
		{2, 10, "unknown_start"},
		{10, 2, "invalid_interval"},
	} {
		missing := item(fmt.Sprint(tc.missing), "")
		reversed := item(fmt.Sprint(tc.reversed), end)
		reversed.End = start
		wantJob := reversed
		wantJob.End = ""
		want := []history.Observation{
			{Repo: repo, Workflow: "wf", Key: history.Key{Run: 1, Attempt: 1, Job: tc.reversed}, Job: wantJob, DurationReason: history.InvalidInterval},
			{Repo: repo, Workflow: "wf", Key: history.Key{Run: 1, Attempt: 1, Job: 11}, Job: measured},
		}
		for _, jobs := range [][]history.Job{{missing, reversed}, {reversed, missing}} {
			for _, gap := range []bool{false, true} {
				name := fmt.Sprintf("missing_start_%d/first_%s/missing_page_%t", tc.missing, jobs[0].ID, gap)
				t.Run(name, func(t *testing.T) {
					pages := transport{
						root + "?page=1": pg(0, 0, 1, !gap, []run{{1, 1, "wf", start}}),
						first:            pg(1, 1, 1, true, []history.Job{jobs[0], measured, jobs[1], measured}),
					}
					reason, calls := tc.reason, 2
					if gap {
						reason, calls = "missing_page", 3
					}
					for i := range 32 {
						got := history.ListJobAttempts(context.Background(), window, pages, true, limits)
						if got.Complete || got.Calls != calls || got.Reason != reason || !slices.Equal(got.Records, want) {
							t.Fatalf("iteration %d: got %+v, want incomplete, %d calls, reason %q, records %+v", i, got, calls, reason, want)
						}
					}
				})
			}
		}
	}
}

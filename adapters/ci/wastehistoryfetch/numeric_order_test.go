package wastehistoryfetch_test

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

func TestReaderOrdersObservationKeysNumerically(t *testing.T) {
	want := []history.Key{
		{Run: 2, Attempt: 2, Job: 2},
		{Run: 2, Attempt: 2, Job: 10},
		{Run: 2, Attempt: 10, Job: 2},
		{Run: 2, Attempt: 10, Job: 10},
		{Run: 10, Attempt: 2, Job: 2},
		{Run: 10, Attempt: 2, Job: 10},
		{Run: 10, Attempt: 10, Job: 2},
		{Run: 10, Attempt: 10, Job: 10},
	}
	start := from.Format(time.RFC3339)
	for _, order := range []string{"forward", "reversed"} {
		t.Run(order, func(t *testing.T) {
			runs := []run{
				{ID: 2, Attempts: 10, Workflow: "wf", Created: start},
				{ID: 10, Attempts: 10, Workflow: "wf", Created: start},
			}
			jobs := []history.Job{item("2", start), item("10", start)}
			if order == "reversed" {
				slices.Reverse(runs)
				slices.Reverse(jobs)
			}

			pages := transport{root + "?page=1": pg(0, 0, 1, true, runs)}
			for _, r := range runs {
				for a := 1; a <= r.Attempts; a++ {
					rows := []history.Job{}
					if a == 2 || a == 10 {
						rows = jobs
					}
					path := fmt.Sprintf("%s/%d/attempts/%d/jobs?page=1", root, r.ID, a)
					pages[path] = pg(r.ID, a, 1, true, rows)
				}
			}
			budget := limits
			budget.Requests = len(pages) + 1
			result := history.ListJobAttempts(context.Background(), window, pages, true, budget)
			if !result.Complete {
				t.Fatalf("incomplete result after %d calls: %s", result.Calls, result.Reason)
			}
			var got []history.Key
			for _, record := range result.Records {
				got = append(got, record.Key)
			}
			if !slices.Equal(got, want) {
				t.Fatalf("observation keys = %v, want %v", got, want)
			}
		})
	}
}

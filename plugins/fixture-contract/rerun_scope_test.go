package contract

import (
	"slices"
	"testing"
)

func TestFreshAttemptRejectsPriorRows(t *testing.T) {
	for _, runner := range []string{"pytest", "jest", "vitest", "go"} {
		t.Run(runner, func(t *testing.T) {
			bind := func(attempt string) (authority, scope, []event) {
				v, j, events := trust(t), job(), rows()
				v.Scope.Runner, v.Scope.Attempt = runner, attempt
				j.Runner, j.Attempt = runner, attempt
				for i := range events {
					events[i].Runner, events[i].Attempt = runner, attempt
				}
				return v, j, events
			}

			oldTrust, oldJob, old := bind("attempt-1")
			newTrust, newJob, current := bind("attempt-2")
			b2 := key{b, 2}
			checkFailure := func(c comparison, complete bool, attempt string) {
				t.Helper()
				check(t, c, complete, b2)
				if got := c.confirmed[b2]; got.Attempt != attempt || got.Result != "failed" {
					t.Fatalf("confirmed B2 was %q on %q, want failed on %q", got.Result, got.Attempt, attempt)
				}
			}
			rerun := func(events []event) comparison {
				return reconcile(newTrust, newJob, collected(), events)
			}

			checkFailure(reconcile(oldTrust, oldJob, collected(), old), true, oldJob.Attempt)
			checkFailure(rerun(current), true, newJob.Attempt)

			// The stale failure has the same test attempt, head and run.
			stale := old[2]
			replaced := slices.Clone(current)
			replaced[2] = stale
			check(t, rerun(replaced), false)
			checkFailure(rerun(append([]event{stale}, current...)), false, newJob.Attempt)
			checkFailure(rerun(append(slices.Clone(current), stale)), false, newJob.Attempt)
			checkFailure(rerun(current), true, newJob.Attempt)
		})
	}
}

package contract

import (
	"slices"
	"testing"
)

func TestPassingRetryRetainsFirstFailure(t *testing.T) {
	for _, runner := range []string{"pytest", "jest", "vitest", "go"} {
		for _, first := range []string{"failed", "error", "passed"} {
			t.Run(runner+"/"+first, func(t *testing.T) {
				v, j := trust(t), job()
				v.Scope.Runner, j.Runner = runner, runner
				v.Terminal = true
				v.Attempts = []outcome{
					{key{a, 1}, "passed"},
					{key{b, 1}, first},
					{key{b, 2}, "passed"},
				}

				// Keep the terminal ledger intact even when a delivery is incomplete.
				events := []event{row(a, 1, "passed"), row(b, 1, first), row(b, 2, "passed")}
				for i := range events {
					events[i].Runner = runner
				}
				var misses []key
				if first != "passed" {
					misses = []key{{b, 1}}
				}
				for _, order := range []string{"forward", "reverse"} {
					t.Run(order, func(t *testing.T) {
						run := func(batch ...event) comparison {
							if order == "reverse" {
								slices.Reverse(batch)
							}
							return reconcile(v, j, collected(), batch)
						}
						a1, b1, b2 := events[0], events[1], events[2]
						check(t, run(a1, b1, b2), true, misses...)
						check(t, run(a1, b1, b2, a1, b1, b2), true, misses...)
						check(t, run(a1, b2), false)
						check(t, run(a1, b1), false, misses...)
					})
				}
			})
		}
	}
}

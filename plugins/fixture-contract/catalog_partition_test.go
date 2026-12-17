package contract

import "testing"

func TestRunnerCatalogPartitionSwap(t *testing.T) {
	for _, runner := range []string{"pytest", "jest", "vitest", "go"} {
		t.Run(runner, func(t *testing.T) {
			j, events := job(), rows()
			j.Runner = runner
			events[0].Result = "failed"
			for i := range events {
				events[i].Runner = runner
			}

			// Attest both failures independently of the reporter rows.
			original, swapped := trust(t), trust(t)
			for _, v := range []*authority{&original, &swapped} {
				v.Scope.Runner = runner
				v.Attempts = []outcome{
					{key{a, 1}, "failed"},
					{key{b, 1}, "passed"},
					{key{b, 2}, "failed"},
				}
			}
			swapped.Catalog = map[string]string{a: "skipped", b: "selected"}

			first := collected()
			second := map[string]string{a: "skipped", b: "selected"}
			check(t, reconcile(original, j, first, events), true, key{b, 2})
			check(t, reconcile(swapped, j, second, events), true, key{a, 1})

			check(t, reconcile(original, j, second, events), false)
			check(t, reconcile(swapped, j, first, events), false)

			check(t, reconcile(original, j, first, events), true, key{b, 2})
			check(t, reconcile(swapped, j, second, events), true, key{a, 1})
		})
	}
}

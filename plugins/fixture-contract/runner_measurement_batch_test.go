package contract

import (
	"reflect"
	"slices"
	"testing"
)

func TestMixedRunnerMeasurementBatch(t *testing.T) {
	runners := []string{"pytest", "jest", "vitest", "go"}
	var batch []coverageDelivery
	for _, k := range []key{{a, 1}, {b, 1}, {b, 2}} {
		for _, runner := range runners {
			path := "src/" + runner + "/selected"
			switch k {
			case key{b, 1}:
				path = "src/" + runner + "/first"
			case key{b, 2}:
				path = "src/" + runner + "/retry"
			}
			d := measurement(k.ID, k.N, []string{path})
			d.runner = runner
			batch = append(batch, d)
		}
	}
	conflict := measurement(b, 2, []string{"src/jest/other"})
	conflict.runner = "jest"

	// Keep the oracle independent of delivery construction and order.
	wantPaths := map[string][3]string{
		"pytest": {"src/pytest/selected", "src/pytest/first", "src/pytest/retry"},
		"jest":   {"src/jest/selected", "src/jest/first", "src/jest/retry"},
		"vitest": {"src/vitest/selected", "src/vitest/first", "src/vitest/retry"},
		"go":     {"src/go/selected", "src/go/first", "src/go/retry"},
	}
	for _, tc := range []struct {
		name        string
		conflicting bool
	}{
		{"complete", false},
		{"jest-conflict", true},
	} {
		deliveries := slices.Clone(batch)
		if tc.conflicting {
			deliveries = append(deliveries, conflict)
		}
		for _, order := range []string{"forward", "reverse"} {
			if order == "reverse" {
				slices.Reverse(deliveries)
			}
			for _, runner := range runners {
				t.Run(tc.name+"/"+order+"/"+runner, func(t *testing.T) {
					v, j := trust(t), job()
					v.Scope.Runner, j.Runner = runner, runner
					native := coverageTrace{events: rows(), exit: 1}
					want := rows()
					for i, path := range wantPaths[runner] {
						native.events[i].Runner = runner
						want[i].Runner = runner
						want[i].Coverage = &[]string{path}
					}
					if tc.conflicting && runner == "jest" {
						want[2].Coverage = nil
					}

					got := joinCoverage(native, deliveries)
					if got.exit != native.exit || len(got.events) != len(want) {
						t.Fatalf("exit %d, rows %d; want %d, %d", got.exit, len(got.events), native.exit, len(want))
					}
					for i, e := range want {
						if !reflect.DeepEqual(got.events[i], e) {
							t.Fatalf("row %v: got %+v (coverage %v), want %+v (coverage %v)", e.key, got.events[i], got.events[i].Coverage, e, e.Coverage)
						}
					}
					c := reconcile(v, j, collected(), got.events)
					check(t, c, true, key{b, 2})
					if evidence := c.confirmed[key{b, 2}]; !reflect.DeepEqual(evidence, want[2]) {
						t.Fatalf("B2 evidence %+v (coverage %v), want %+v (coverage %v)", evidence, evidence.Coverage, want[2], want[2].Coverage)
					}
				})
			}
		}
	}
}

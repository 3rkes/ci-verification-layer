package coverageinput

import (
	"bytes"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

func fixture(runner string, ids ...string) FullRun {
	return FullRun{Binding: Binding{"example/widgets", strings.Repeat("b", 40), runner, "full", "1"}, InventoryID: "discovery-1", Inventory: ids, Complete: true, CoverageComplete: true}
}
func delivery(run FullRun, id string, paths ...string) map[string]any {
	e := map[string]any{"version": "test-events.v1", "repo": run.Repo, "head_sha": run.Head, "runner": run.Runner, "run_id": run.Run, "run_attempt_id": run.Attempt, "test_id": id, "test_attempt": 1, "result": "passed", "duration_ms": 0, "observed_at": "2026-12-01T00:00:00Z"}
	if paths != nil {
		e["coverage"] = paths
	}
	return e
}
func wire(t *testing.T, e map[string]any) []byte {
	t.Helper()
	b, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestRunnerIDs(t *testing.T) {
	for runner, id := range map[string]string{"go": "example/p.TestRun/sub_case", "pytest": "t.py::test_it[param x]", "jest": " a.test.ts > handles [x] ", "vitest": "a.spec.ts > ü + (case)"} {
		t.Run(runner, func(t *testing.T) {
			run := fixture(runner, id)
			raw := wire(t, delivery(run, id, []string{}...))
			got := Normalize(run, [][]byte{raw, raw})
			if !got.Usable || len(got.Tests) != 1 || got.Tests[0].ID != id || got.Tests[0].Coverage == nil || len(got.Tests[0].Coverage) != 0 {
				t.Fatal(got)
			}
		})
	}
}
func TestCanonical(t *testing.T) {
	a, b := "tests/test_a.py::test_empty", "tests/test_b.py::test_case[x y]"
	run := fixture("pytest", b, a)
	retry := delivery(run, b, "src/a.py")
	retry["test_attempt"] = 2
	events := [][]byte{wire(t, delivery(run, b, "src/b.py")), wire(t, retry), wire(t, delivery(run, a, []string{}...))}
	want, err := os.ReadFile("testdata/expected.json")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		got, err := json.MarshalIndent(Normalize(run, events), "", "  ")
		if err != nil || !bytes.Equal(append(got, '\n'), want) {
			t.Fatalf("%s, %v", got, err)
		}
		slices.Reverse(events)
		slices.Reverse(run.Inventory)
	}
}
func TestUnusable(t *testing.T) {
	for _, tc := range []struct {
		field  string
		value  any
		reason string
	}{
		{"repo", "other", "binding_mismatch"}, {"runner", "jest", "binding_mismatch"}, {"head_sha", strings.Repeat("a", 40), "binding_mismatch"}, {"run_id", "other", "binding_mismatch"}, {"run_attempt_id", "2", "binding_mismatch"}, {"test_id", "another", "orphan_test"},
		{"coverage", nil, "invalid_event"}, {"coverage", []string{"../outside"}, "invalid_event"}, {"coverage", []string{"x", "x"}, "invalid_event"}, {"source", "forbidden", "invalid_event"}, {"duration_ms", -1, "invalid_event"},
	} {
		t.Run(tc.field, func(t *testing.T) {
			run := fixture("go", "T")
			e := delivery(run, "T", "x")
			e[tc.field] = tc.value
			got := Normalize(run, [][]byte{wire(t, e)})
			if got.Usable || !slices.Contains(got.Reasons, tc.reason) || got.Tests[0].Coverage != nil {
				t.Fatal(got)
			}
		})
	}
}
func TestMeasurement(t *testing.T) {
	run := fixture("go", "T")
	raw := wire(t, delivery(run, "T", "x"))
	unknown := wire(t, delivery(run, "T"))
	check := func(events [][]byte, reasons ...string) {
		t.Helper()
		got := Normalize(run, events)
		if got.Usable || !slices.Equal(got.Reasons, reasons) {
			t.Fatal(got)
		}
		if run.Complete && got.Tests[0].Coverage != nil {
			t.Fatal(got.Tests)
		}
	}
	check(nil, "missing_test")
	check([][]byte{unknown}, "unknown_coverage")
	check([][]byte{raw, unknown}, "conflicting_duplicate", "unknown_coverage")
	check([][]byte{unknown, raw}, "conflicting_duplicate", "unknown_coverage")
	run.CoverageComplete = false
	check([][]byte{raw}, "incomplete_coverage")
	run.CoverageComplete = true
	run.Complete = false
	check([][]byte{raw}, "partial_run")
}

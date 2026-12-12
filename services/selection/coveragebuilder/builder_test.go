package coveragebuilder

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/coverageinput"
)

type memoryStore map[Reference][]byte

func (s memoryStore) Put(_ context.Context, ref Reference, data []byte) error {
	s[ref] = slices.Clone(data)
	return nil
}

func (s memoryStore) Get(_ context.Context, ref Reference, limit int) ([]byte, error) {
	data, ok := s[ref]
	if !ok || len(data) > limit {
		return nil, errors.New("object unavailable")
	}
	return data, nil
}

func delivery(t *testing.T, run coverageinput.FullRun, id string, paths []string) []byte {
	t.Helper()
	event := map[string]any{
		"version": "test-events.v1", "repo": run.Repo, "head_sha": run.Head,
		"runner": run.Runner, "run_id": run.Run, "run_attempt_id": run.Attempt,
		"test_id": id, "test_attempt": 1, "result": "passed",
		"observed_at": "2026-01-01T00:00:00Z", "duration_ms": 1, "coverage": paths,
	}
	data, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestRevisionBoundMap(t *testing.T) {
	for runner, id := range map[string]string{
		"go": "example.invalid/mod TestGroup/sub case", "pytest": "t.py::test_case[a b]",
		"jest": "suite.spec.ts > handles /", "vitest": "a.test.ts::suite > row [1]",
	} {
		t.Run(runner, func(t *testing.T) {
			ctx := context.Background()
			run := coverageinput.FullRun{
				Binding: coverageinput.Binding{Repo: "fixture/unit", Head: strings.Repeat("a", 40), Runner: runner, Run: "full", Attempt: "1"},
				InventoryID: "suite", Inventory: []string{id, "empty"}, Complete: true, CoverageComplete: true,
			}
			store := memoryStore{}
			measured := delivery(t, run, id, []string{"src/a"})
			empty := delivery(t, run, "empty", []string{})
			ref, err := Build(ctx, store, run, [][]byte{measured, empty})
			if err != nil {
				t.Fatal(err)
			}
			slices.Reverse(run.Inventory)
			again, err := Build(ctx, store, run, [][]byte{empty, measured})
			if err != nil || ref != again {
				t.Fatal("unstable reference", err)
			}
			result := Resolve(ctx, store, ref, run)
			if result.FullSuite || len(result.Coverage) != 1 || !slices.Equal(result.Coverage["src/a"], []string{id}) {
				t.Fatalf("unexpected result %+v", result)
			}
			for _, invalid := range [][][]byte{
				{measured}, {measured, delivery(t, run, "empty", nil)}, {measured, []byte("{}")},
			} {
				if _, err := Build(ctx, store, run, invalid); err == nil {
					t.Fatal("published invalid evidence")
				}
			}
			fallback := func(r coverageinput.FullRun) {
				t.Helper()
				got := Resolve(ctx, store, ref, r)
				if !got.FullSuite || got.Coverage != nil {
					t.Fatal("retained candidate evidence", got)
				}
			}
			for _, change := range []func(*coverageinput.FullRun){
				func(r *coverageinput.FullRun) { r.Head = strings.Repeat("b", 40) },
				func(r *coverageinput.FullRun) { r.Repo = "fixture/other" },
				func(r *coverageinput.FullRun) { r.InventoryID = "other" },
				func(r *coverageinput.FullRun) { r.Inventory = []string{id, "replacement"} },
				func(r *coverageinput.FullRun) { r.Attempt = "2" },
			} {
				other := run
				change(&other)
				fallback(other)
			}
			store[ref][0] ^= 1
			fallback(run)
			delete(store, ref)
			fallback(run)
		})
	}
}

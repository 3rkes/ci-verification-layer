package snapshotread_test

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/3rkes/ci-verification-layer/services/selection/coverageinput"
	"github.com/3rkes/ci-verification-layer/services/selection/snapshotread"
)

func TestNormalizedHandoff1380(t *testing.T) {
	limitID := strings.Repeat("é", 512)
	paths := make([]string, 8191)
	for i := range paths {
		paths[i] = fmt.Sprintf("src/file%04d.go", i)
	}
	for _, tc := range []struct {
		name, id string
		coverage []string
		expired  bool
		reason   snapshotread.Reason
	}{
		{"1024_bytes", limitID, []string{}, false, ""},
		{"1025_bytes", limitID + "a", []string{}, false, snapshotread.Invalid},
		// Two tests plus all path observations count toward the reader limit.
		{"8192_entries", "B", paths[:8190], false, ""},
		{"8193_entries", "B", paths, false, snapshotread.Invalid},
		{"measured_empty", "B", []string{}, false, ""},
		{"unknown", "B", nil, false, snapshotread.Invalid},
		{"expired_request", "B", []string{}, true, snapshotread.Late},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stamp := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
			binding := coverageinput.Binding{Repo: "fixture/repo", Head: strings.Repeat("a", 40), Runner: "go", Run: "run", Attempt: "1"}
			want := snapshotread.Expected{Binding: binding, InventoryID: "suite", Tests: []string{"A", tc.id}, Earliest: stamp}
			run := coverageinput.FullRun{Binding: binding, InventoryID: "suite", Inventory: []string{tc.id, "A"}, Complete: true, CoverageComplete: true}

			deadline := time.Now().Add(3 * time.Second)
			if tc.expired {
				deadline = time.Now().Add(-time.Second)
			}
			ctx, cancel := context.WithDeadline(context.Background(), deadline)
			defer cancel()

			event := func(id string, coverage []string) []byte {
				t.Helper()
				fields := map[string]any{
					"version": "test-events.v1", "repo": binding.Repo, "head_sha": binding.Head,
					"runner": binding.Runner, "run_id": binding.Run, "run_attempt_id": binding.Attempt,
					"test_id": id, "test_attempt": 1, "result": "passed", "duration_ms": 1,
					"observed_at": stamp.Format(time.RFC3339),
				}
				if coverage != nil {
					fields["coverage"] = coverage
				}
				raw, err := json.Marshal(fields)
				if err != nil {
					t.Fatal(err)
				}
				return raw
			}
			e := coverageinput.Normalize(run, [][]byte{event(tc.id, tc.coverage), event("A", []string{})})
			tests := []coverageinput.Test{{ID: "A", Coverage: []string{}}, {ID: tc.id, Coverage: tc.coverage}}
			if !reflect.DeepEqual(e.Tests, tests) {
				t.Fatal("normalized inventory or coverage differs from synthetic inputs")
			}
			if tc.coverage == nil {
				if e.Usable || !reflect.DeepEqual(e.Reasons, []string{"unknown_coverage"}) {
					t.Fatalf("unknown coverage: usable=%t reasons=%v", e.Usable, e.Reasons)
				}
			} else if !e.Usable || len(e.Reasons) != 0 {
				t.Fatalf("unexpected normalization failure: %v", e.Reasons)
			}

			source := make(chan snapshotread.Fixture, 1)
			source <- snapshotread.Fixture{Evidence: e, MeasuredAt: stamp}
			got := snapshotread.Read(ctx, want, source)
			if got.Reason != tc.reason || got.FullSuite() != (tc.reason != "") {
				t.Fatalf("reason=%q full suite=%t, want reason=%q", got.Reason, got.FullSuite(), tc.reason)
			}
			if tc.reason != "" {
				if got.Evidence != nil {
					t.Fatal("reader returned evidence on rejection")
				}
				return
			}
			if !reflect.DeepEqual(got.Evidence, &e) {
				t.Fatal("reader did not preserve normalized evidence")
			}
		})
	}
}

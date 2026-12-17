package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

func TestRunnerKindMatrix(t *testing.T) {
	rows := []struct{ runner, kind string }{
		{"pytest", "pytest_nodeid"},
		{"jest", "jest_test"},
		{"vitest", "vitest_test"},
		{"go", "go_test"},
	}
	const supplied = "matrix-decision"
	const rule = "outside_coverage_and_import_graph"
	seen := map[string]bool{supplied: true}
	for _, row := range rows {
		binding := Binding{
			Version: "selection.v1", Repo: "example/widgets", Runner: row.runner,
			BaseSHA: strings.Repeat("a", 40), HeadSHA: strings.Repeat("b", 40),
			InventoryID: "matrix-inventory",
		}
		body, err := json.Marshal(Request{
			Binding: binding, Kind: "request", Inventory: []string{"alpha", "beta", "gamma"},
			ChangedFiles: []Change{{Status: "modified", Path: "src/cart"}},
		})
		if err != nil {
			t.Fatal(err)
		}
		for _, second := range rows {
			t.Run(row.runner+"/"+second.kind, func(t *testing.T) {
				var calls atomic.Int32
				h := NewHandler(func(_ context.Context, req Request) (Decision, *float64, error) {
					calls.Add(1)
					if req.Binding != binding {
						t.Errorf("selector binding = %+v, want %+v", req.Binding, binding)
					}
					confidence, cutoff := 0.99, 0.8
					return Decision{
						Binding: binding, Kind: "response", DecisionID: supplied, Confidence: &confidence,
						Selected: []Selection{{Kind: row.kind, TestID: "beta"}, {Kind: second.kind, TestID: "alpha"}},
						Skipped:  []Skip{{TestID: "gamma", Reason: Reason{Rule: rule}}},
					}, &cutoff, nil
				})
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body)))
				if n := calls.Load(); n != 1 {
					t.Fatalf("selector called %d times, want 1", n)
				}
				if rec.Code != http.StatusOK {
					t.Fatalf("status %d: %s", rec.Code, rec.Body)
				}
				var got map[string]any
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				want := map[string]any{
					"version": binding.Version, "repo": binding.Repo, "runner": row.runner,
					"base_sha": binding.BaseSHA, "head_sha": binding.HeadSHA,
					"inventory_id": binding.InventoryID, "kind": "response",
				}
				if second.kind == row.kind {
					want["decision_id"] = supplied
					want["full_suite"] = false
					want["confidence"] = 0.99
					want["selected"] = []any{
						map[string]any{"kind": row.kind, "test_id": "beta"},
						map[string]any{"kind": row.kind, "test_id": "alpha"},
					}
					want["skipped"] = []any{map[string]any{"test_id": "gamma", "reason": map[string]any{"rule": rule}}}
				} else {
					id, _ := got["decision_id"].(string)
					if strings.TrimSpace(id) == "" || seen[id] {
						t.Fatalf("expected fresh decision ID, got %q", id)
					}
					seen[id] = true
					want["decision_id"] = id
					want["full_suite"] = true
					want["fallback_reason"] = "invalid_data"
					want["selected"] = []any{}
					want["skipped"] = []any{}
				}
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("response = %s, want %+v", rec.Body, want)
				}
			})
		}
	}
}

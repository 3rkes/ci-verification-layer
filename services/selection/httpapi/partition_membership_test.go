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

func TestEqualSizePartitionMembership(t *testing.T) {
	binding := Binding{
		Version: "selection.v1", Repo: "example/widgets",
		BaseSHA: strings.Repeat("a", 40), HeadSHA: strings.Repeat("b", 40),
		Runner: "pytest", InventoryID: "partition-4",
	}
	body, err := json.Marshal(Request{
		Binding: binding, Kind: "request", Inventory: []string{"alpha", "beta", "gamma", "delta"},
		ChangedFiles: []Change{{Status: "modified", Path: "src/cart.py"}},
	})
	if err != nil {
		t.Fatal(err)
	}

	const supplied = "partition-decision"
	seen := map[string]bool{supplied: true}
	// Keep both first entries and the total count fixed across all cases.
	for _, tc := range []struct {
		name, secondSelected, secondSkipped string
		complete                            bool
	}{
		{"permuted complete partition", "alpha", "beta", true},
		{"duplicate selected", "gamma", "beta", false},
		{"duplicate skipped", "alpha", "delta", false},
		{"foreign skipped", "alpha", "foreign", false},
		{"selected also skipped", "alpha", "alpha", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			confidence, score, cutoff := 0.95, 0.1, 0.8
			candidate := Decision{
				Binding: binding, Kind: "response", DecisionID: supplied, Confidence: &confidence,
				Selected: []Selection{
					{Kind: "pytest_nodeid", TestID: "gamma"},
					{Kind: "pytest_nodeid", TestID: tc.secondSelected},
				},
				Skipped: []Skip{
					{TestID: "delta", Reason: Reason{Rule: "outside_coverage_and_import_graph"}},
					{TestID: tc.secondSkipped, Reason: Reason{Rule: "model_score", Score: &score}},
				},
			}
			var calls atomic.Int32
			h := NewHandler(func(context.Context, Request) (Decision, *float64, error) {
				calls.Add(1)
				return candidate, &cutoff, nil
			})
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body)))
			if n := calls.Load(); n != 1 {
				t.Fatalf("selector calls = %d, want 1", n)
			}
			if rec.Code != http.StatusOK {
				t.Fatalf("status %d: %s", rec.Code, rec.Body)
			}

			var got map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			want := map[string]any{
				"version": binding.Version, "repo": binding.Repo, "base_sha": binding.BaseSHA,
				"head_sha": binding.HeadSHA, "runner": binding.Runner, "inventory_id": binding.InventoryID,
				"kind": "response", "full_suite": !tc.complete,
			}
			if tc.complete {
				want["decision_id"] = supplied
				want["confidence"] = 0.95
				want["selected"] = []any{
					map[string]any{"kind": "pytest_nodeid", "test_id": "gamma"},
					map[string]any{"kind": "pytest_nodeid", "test_id": "alpha"},
				}
				want["skipped"] = []any{
					map[string]any{"test_id": "delta", "reason": map[string]any{"rule": "outside_coverage_and_import_graph"}},
					map[string]any{"test_id": "beta", "reason": map[string]any{"rule": "model_score", "score": 0.1}},
				}
			} else {
				id, _ := got["decision_id"].(string)
				if strings.TrimSpace(id) == "" || seen[id] {
					t.Fatalf("expected fresh decision ID, got %q", id)
				}
				seen[id] = true
				want["decision_id"] = id
				want["fallback_reason"] = "invalid_data"
				want["selected"] = []any{}
				want["skipped"] = []any{}
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("response = %v, want %v", got, want)
			}
		})
	}
}

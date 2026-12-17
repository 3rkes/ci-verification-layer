package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func TestNilSelectorFallbackPrecedence(t *testing.T) {
	request := func(name string) map[string]any {
		return map[string]any{
			"version": "selection.v1", "kind": "request", "runner": "pytest",
			"repo": "example/" + name, "inventory_id": "inventory-" + name,
			"base_sha": strings.Repeat("c", 40), "head_sha": strings.Repeat(name, 40),
			"inventory":     []string{"test_" + name + ".py::test_run", "test_" + name + ".py::test_skip"},
			"changed_files": []Change{{Status: "modified", Path: name + ".py"}},
		}
	}
	a, b := request("a"), request("b")
	badInventory := maps.Clone(b)
	badInventory["inventory"] = nil
	badRepo := maps.Clone(a)
	badRepo["repo"] = nil

	post := func(h http.Handler, input map[string]any, status int) map[string]any {
		t.Helper()
		body, err := json.Marshal(input)
		if err != nil {
			t.Fatal(err)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body)))
		if rec.Code != status {
			t.Fatalf("%s: status %d, want %d: %s", body, rec.Code, status, rec.Body)
		}
		if status == http.StatusBadRequest {
			if rec.Body.String() != "run full suite\n" {
				t.Fatalf("unexpected unbound response: %q", rec.Body.String())
			}
			return nil
		}
		var got map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		return got
	}

	h := NewHandler(nil)
	seen := map[string]bool{}
	fallbackCheck := func(input map[string]any, reason string) {
		t.Helper()
		got := post(h, input, http.StatusOK)
		id, _ := got["decision_id"].(string)
		if strings.TrimSpace(id) == "" || seen[id] {
			t.Fatalf("expected fresh decision ID, got %q", id)
		}
		seen[id] = true
		want := map[string]any{
			"version": input["version"], "repo": input["repo"], "runner": input["runner"],
			"base_sha": input["base_sha"], "head_sha": input["head_sha"], "inventory_id": input["inventory_id"],
			"kind": "response", "decision_id": id, "full_suite": true, "fallback_reason": reason,
			"selected": []any{}, "skipped": []any{},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("fallback = %v, want %v", got, want)
		}
	}
	fallbackCheck(a, "error")
	fallbackCheck(badInventory, "invalid_data")
	fallbackCheck(b, "error")
	post(h, badRepo, http.StatusBadRequest)
	fallbackCheck(a, "error")

	control := NewHandler(func(_ context.Context, r Request) (Decision, *float64, error) {
		confidence, cutoff := 0.95, 0.8
		return Decision{
			Binding: r.Binding, Kind: "response", DecisionID: "control-" + r.InventoryID, Confidence: &confidence,
			Selected: []Selection{{Kind: "pytest_nodeid", TestID: r.Inventory[0]}},
			Skipped:  []Skip{{TestID: r.Inventory[1], Reason: Reason{Rule: "outside_coverage_and_import_graph"}}},
		}, &cutoff, nil
	})
	for _, input := range []map[string]any{a, b} {
		got := post(control, input, http.StatusOK)
		ids := input["inventory"].([]string)
		selected := []any{map[string]any{"kind": "pytest_nodeid", "test_id": ids[0]}}
		skipped := []any{map[string]any{"test_id": ids[1], "reason": map[string]any{"rule": "outside_coverage_and_import_graph"}}}
		if got["full_suite"] != false || got["inventory_id"] != input["inventory_id"] || !reflect.DeepEqual(got["selected"], selected) || !reflect.DeepEqual(got["skipped"], skipped) {
			t.Fatalf("unexpected subset for %v: %v", ids, got)
		}
	}
}

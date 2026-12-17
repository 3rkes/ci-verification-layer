package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

func TestRejectContradictoryFullSuite(t *testing.T) {
	body := fixture(t, "request")
	var base Decision
	if err := json.Unmarshal([]byte(fixture(t, "full-suite")), &base); err != nil {
		t.Fatal(err)
	}
	subset := positive(t)
	seen := map[string]bool{base.DecisionID: true}
	for _, tc := range []struct {
		name string
		edit func(*Decision)
	}{
		{"clean", nil},
		{"selected work", func(d *Decision) { d.Selected = subset.Selected }},
		{"reasoned skip", func(d *Decision) { d.Skipped = subset.Skipped }},
		{"confidence", func(d *Decision) { d.Confidence = subset.Confidence }},
		{"nil selected", func(d *Decision) { d.Selected = nil }},
		{"nil skipped", func(d *Decision) { d.Skipped = nil }},
		{"unknown reason", func(d *Decision) { d.FallbackReason = "unknown_reason" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			candidate := base
			if tc.edit != nil {
				tc.edit(&candidate)
			}
			var calls atomic.Int32
			h := NewHandler(func(context.Context, Request) (Decision, *float64, error) {
				calls.Add(1)
				cutoff := 0.8
				return candidate, &cutoff, nil
			})
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
			if n := calls.Load(); n != 1 {
				t.Fatalf("selector called %d times, want 1", n)
			}
			if rec.Code != http.StatusOK {
				t.Fatalf("status %d: %s", rec.Code, rec.Body)
			}

			// Compare JSON values so null, missing fields and empty arrays stay distinct.
			var got map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			wantID, wantReason := base.DecisionID, base.FallbackReason
			if tc.edit != nil {
				id, _ := got["decision_id"].(string)
				if strings.TrimSpace(id) == "" || seen[id] {
					t.Fatalf("expected fresh decision ID, got %q", id)
				}
				seen[id] = true
				wantID, wantReason = id, "invalid_data"
			}
			want := map[string]any{
				"version": "selection.v1", "repo": "example/widgets",
				"base_sha": strings.Repeat("a", 40), "head_sha": strings.Repeat("b", 40),
				"runner": "pytest", "inventory_id": "inventory-7",
				"kind": "response", "decision_id": wantID,
				"full_suite": true, "fallback_reason": wantReason,
				"selected": []any{}, "skipped": []any{},
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("response = %v, want %v", got, want)
			}
		})
	}
}

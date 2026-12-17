package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func checkMissingEvidence(t *testing.T, candidate Decision, wantFallback bool) {
	t.Helper()
	body := fixture(t, "request")
	h := NewHandler(func(context.Context, Request) (Decision, *float64, error) {
		cutoff := 0.8
		return candidate, &cutoff, nil
	})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}

	// Compare JSON objects so omitted fields, null and empty arrays stay distinct.
	var got, want map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if wantFallback {
		id, _ := got["decision_id"].(string)
		if strings.TrimSpace(id) == "" || id == candidate.DecisionID {
			t.Fatalf("expected fresh decision ID: %s", rec.Body)
		}
		var binding Binding
		if err := json.Unmarshal([]byte(body), &binding); err != nil {
			t.Fatal(err)
		}
		want = map[string]any{
			"version": binding.Version, "repo": binding.Repo,
			"base_sha": binding.BaseSHA, "head_sha": binding.HeadSHA,
			"runner": binding.Runner, "inventory_id": binding.InventoryID,
			"kind": "response", "decision_id": id,
			"full_suite": true, "fallback_reason": "invalid_data",
			"selected": []any{}, "skipped": []any{},
		}
	} else if err := json.Unmarshal([]byte(fixture(t, "selection")), &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %s, want %v", rec.Body, want)
	}
}

func TestMissingEvidenceRejectsSubsetResidue(t *testing.T) {
	subset := positive(t)
	for name, edit := range map[string]func(*Decision){
		"selected":            func(d *Decision) { d.Selected = subset.Selected },
		"skipped_with_reason": func(d *Decision) { d.Skipped = subset.Skipped },
		"zero_confidence":     func(d *Decision) { d.Confidence = new(float64) },
		"missing_selected":    func(d *Decision) { d.Selected = nil },
		"missing_skipped":     func(d *Decision) { d.Skipped = nil },
	} {
		t.Run(name, func(t *testing.T) {
			d := Decision{
				Binding: subset.Binding, Kind: "response", DecisionID: subset.DecisionID,
				FullSuite: true, FallbackReason: "missing_evidence",
				Selected: []Selection{}, Skipped: []Skip{},
			}
			edit(&d)
			checkMissingEvidence(t, d, true)
		})
	}
}

func TestMissingEvidenceRejectsReducedDecision(t *testing.T) {
	d := positive(t)
	d.FallbackReason = "missing_evidence"
	checkMissingEvidence(t, d, true)
	d.FallbackReason = ""
	checkMissingEvidence(t, d, false)
}

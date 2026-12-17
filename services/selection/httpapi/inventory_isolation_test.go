package httpapi

import (
	"context"
	"reflect"
	"slices"
	"testing"
)

func TestInventoryIsolation1450(t *testing.T) {
	body := fixture(t, "request")
	for _, tc := range []struct {
		name      string
		alterSkip bool
	}{
		{"reject_substituted_skip", true},
		{"accept_original_decision", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := positive(t)
			decision := positive(t)
			sel := func(_ context.Context, req Request) (Decision, *float64, error) {
				cutoff := 0.8
				i := slices.Index(req.Inventory, want.Skipped[0].TestID)
				if i < 0 || !want.valid(req, &cutoff) {
					t.Error("expected a valid original decision covering the request")
					return decision, &cutoff, nil
				}
				req.Inventory[i] = "tests/test_user.py::test_substitute_1450"
				if tc.alterSkip {
					decision.Skipped[0].TestID = req.Inventory[i]
				}
				if decision.valid(req, &cutoff) != tc.alterSkip {
					t.Error("only the altered decision should match the substituted inventory")
				}
				return decision, &cutoff, nil
			}

			code, got := call(t, NewHandler(sel).(handler), context.Background(), body)
			if code != 200 {
				t.Fatalf("HTTP status %d, want 200", code)
			}
			if !tc.alterSkip {
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("original decision changed: got %+v, want %+v", got, want)
				}
				return
			}
			expectFull(t, got, want.Binding, "invalid_data")
			if got.DecisionID == "" || got.DecisionID == want.DecisionID ||
				len(got.Selected) != 0 || len(got.Skipped) != 0 || got.Confidence != nil {
				t.Fatalf("expected a fresh fallback without subset or confidence: %+v", got)
			}
		})
	}
}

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

func TestSHARequestAndDecisionBinding(t *testing.T) {
	base, head := strings.Repeat("a", 64), strings.Repeat("b", 64)
	seen := make(map[string]bool)
	for _, tc := range []struct {
		name                       string
		requestBase, requestHead   string
		decisionBase, decisionHead string
		unbound                    bool
	}{
		{"exact", base, head, base, head, false},
		{"returned_base_last_nibble", base, head, base[:63] + "c", head, false},
		{"returned_head_last_nibble", base, head, base, head[:63] + "c", false},
		{"returned_base_prefix", base, head, base[:40], head, false},
		{"returned_head_prefix", base, head, base, head[:40], false},
		{"request_base_short", base[:63], head, base, head, true},
		{"request_head_short", base, head[:63], base, head, true},
		{"request_base_nonhex", base[:63] + "g", head, base, head, true},
		{"request_head_nonhex", base, head[:63] + "g", base, head, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := shaBindingFixture(t, "request")
			req["base_sha"], req["head_sha"] = tc.requestBase, tc.requestHead
			body, err := json.Marshal(req)
			if err != nil {
				t.Fatal(err)
			}
			subset := positive(t)
			subset.BaseSHA, subset.HeadSHA = tc.decisionBase, tc.decisionHead
			var calls atomic.Int32
			h := NewHandler(func(context.Context, Request) (Decision, *float64, error) {
				calls.Add(1)
				cutoff := 0.8
				return subset, &cutoff, nil
			})
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body)))
			if tc.unbound {
				if rec.Code != http.StatusBadRequest || calls.Load() != 0 || strings.TrimSpace(rec.Body.String()) != "run full suite" {
					t.Fatalf("unbound request: status %d, calls %d, body %q", rec.Code, calls.Load(), rec.Body.String())
				}
				return
			}
			if rec.Code != http.StatusOK || calls.Load() != 1 {
				t.Fatalf("bound request: status %d, calls %d", rec.Code, calls.Load())
			}
			var got map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			want := shaBindingFixture(t, "selection")
			want["base_sha"], want["head_sha"] = base, head
			if tc.decisionBase != base || tc.decisionHead != head {
				id, _ := got["decision_id"].(string)
				if strings.TrimSpace(id) == "" || id == subset.DecisionID || seen[id] {
					t.Fatalf("expected fresh fallback ID, got %q", id)
				}
				seen[id] = true
				want["decision_id"] = id
				want["full_suite"] = true
				want["fallback_reason"] = "invalid_data"
				want["selected"], want["skipped"] = []any{}, []any{}
				delete(want, "confidence")
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("response = %v, want %v", got, want)
			}
		})
	}
}

func shaBindingFixture(t *testing.T, name string) map[string]any {
	t.Helper()
	var fields map[string]any
	if err := json.Unmarshal([]byte(fixture(t, name)), &fields); err != nil {
		t.Fatal(err)
	}
	return fields
}

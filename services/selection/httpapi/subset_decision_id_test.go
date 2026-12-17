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
	"unicode/utf8"
)

func TestSubsetDecisionIDBoundary(t *testing.T) {
	body := fixture(t, "request")
	limit := strings.Repeat("界", 1024)
	seen := make(map[string]bool)
	for _, tc := range []struct {
		name, id string
		accept   bool
	}{
		{"empty", "", false},
		{"Unicode whitespace", "\u2003\u00a0", false},
		{"embedded control", "a\x01b", false},
		{"invalid UTF-8", string([]byte{'a', 0xff, 'b'}), false},
		{"replacement character", "a\ufffdb", false},
		{"1025 scalars", limit + "界", false},
		{"1024 scalars", limit, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			candidate := positive(t)
			candidate.DecisionID = tc.id
			var calls atomic.Int32
			h := NewHandler(func(context.Context, Request) (Decision, *float64, error) {
				calls.Add(1)
				cutoff := 0.8
				return candidate, &cutoff, nil
			})
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
			if n := calls.Load(); n != 1 {
				t.Fatalf("selector calls = %d, want 1", n)
			}
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", rec.Code)
			}
			// encoding/json silently substitutes U+FFFD for malformed UTF-8.
			raw := rec.Body.Bytes()
			if !utf8.Valid(raw) {
				t.Fatal("invalid UTF-8 in response")
			}
			var got map[string]any
			if err := json.Unmarshal(raw, &got); err != nil {
				t.Fatal(err)
			}
			id, _ := got["decision_id"].(string)
			if strings.ContainsRune(id, utf8.RuneError) {
				t.Fatalf("replacement character in decision ID %q", id)
			}

			var want map[string]any
			if err := json.Unmarshal([]byte(fixture(t, "selection")), &want); err != nil {
				t.Fatal(err)
			}
			want["decision_id"] = tc.id
			if !tc.accept {
				if strings.TrimSpace(id) == "" || id == tc.id || seen[id] {
					t.Fatalf("expected fresh fallback ID, got %q", id)
				}
				seen[id] = true
				want["decision_id"] = id
				want["full_suite"] = true
				want["fallback_reason"] = "invalid_data"
				want["selected"] = []any{}
				want["skipped"] = []any{}
				delete(want, "confidence")
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("response = %v, want %v", got, want)
			}
		})
	}
}

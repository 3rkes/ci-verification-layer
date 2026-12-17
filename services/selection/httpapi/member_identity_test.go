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

func checkMember1613(t *testing.T, key, replacement string, status int, wantCalls int32) {
	t.Helper()
	body := fixture(t, "request")
	if strings.Count(body, key) != 1 {
		t.Fatalf("expected one %s in request fixture", key)
	}
	body = strings.Replace(body, key, replacement, 1)
	selection := positive(t)
	var calls atomic.Int32
	h := NewHandler(func(_ context.Context, req Request) (Decision, *float64, error) {
		calls.Add(1)
		if req.Binding != selection.Binding {
			t.Errorf("binding changed: %+v", req.Binding)
		}
		cutoff := 0.8
		return selection, &cutoff, nil
	})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
	if rec.Code != status || calls.Load() != wantCalls {
		t.Fatalf("status %d, calls %d, want %d and %d: %s", rec.Code, calls.Load(), status, wantCalls, rec.Body)
	}
	if status == http.StatusBadRequest {
		if rec.Body.String() != "run full suite\n" {
			t.Fatalf("expected plain error without decision: %q", rec.Body.String())
		}
		return
	}
	var got Decision
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	want := selection
	if wantCalls == 0 {
		if strings.TrimSpace(got.DecisionID) == "" {
			t.Fatal("missing fallback decision ID")
		}
		want = Decision{Binding: selection.Binding, Kind: "response", DecisionID: got.DecisionID, FullSuite: true, FallbackReason: "invalid_data", Selected: []Selection{}, Skipped: []Skip{}}
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestBindingMemberIdentity(t *testing.T) {
	const repo = `"repo"`
	const escaped = `"r\u0065po"`
	t.Run("plain_first", func(t *testing.T) {
		checkMember1613(t, repo, repo+`: "other/widgets", `+escaped, http.StatusBadRequest, 0)
	})
	t.Run("escaped_first", func(t *testing.T) {
		checkMember1613(t, repo, escaped+`: "other/widgets", `+repo, http.StatusBadRequest, 0)
	})
	t.Run("inventory_case", func(t *testing.T) { checkMember1613(t, `"inventory_id"`, `"Inventory_id"`, http.StatusBadRequest, 0) })
	t.Run("escaped_only", func(t *testing.T) { checkMember1613(t, repo, escaped, http.StatusOK, 1) })
}

func TestPayloadMemberIdentity(t *testing.T) {
	const status = `"status"`
	const escaped = `"st\u0061tus"`
	// Both values fit the rename so only the duplicate makes the change invalid.
	t.Run("plain_first", func(t *testing.T) { checkMember1613(t, status, status+`: "renamed", `+escaped, http.StatusOK, 0) })
	t.Run("escaped_first", func(t *testing.T) { checkMember1613(t, status, escaped+`: "renamed", `+status, http.StatusOK, 0) })
	t.Run("kind_case", func(t *testing.T) { checkMember1613(t, `"kind"`, `"Kind"`, http.StatusOK, 0) })
}

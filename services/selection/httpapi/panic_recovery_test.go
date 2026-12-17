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

func TestSelectorPanicRecovery1451(t *testing.T) {
	const sentinel = "synthetic-selector-panic-1451"
	body := fixture(t, "request")
	want := positive(t)
	var calls atomic.Int32
	h := NewHandler(func(context.Context, Request) (Decision, *float64, error) {
		if calls.Add(1) == 1 {
			panic(sentinel)
		}
		cutoff := 0.8
		return want, &cutoff, nil
	})

	post := func(n int32) Decision {
		t.Helper()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
		if got := calls.Load(); got != n {
			t.Fatalf("request %d: got %d selector calls", n, got)
		}
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/json" {
			t.Fatalf("request %d: status %d, headers %v", n, rec.Code, rec.Header())
		}
		if strings.Contains(rec.Body.String(), sentinel) {
			t.Fatalf("request %d: panic sentinel in response body", n)
		}
		for _, values := range rec.Header() {
			for _, value := range values {
				if strings.Contains(value, sentinel) {
					t.Fatalf("request %d: panic sentinel in response header", n)
				}
			}
		}
		var got Decision
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("request %d: %v", n, err)
		}
		return got
	}

	expectFull(t, post(1), want.Binding, "error")
	if got := post(2); !reflect.DeepEqual(got, want) {
		t.Fatalf("decision after recovery = %+v, want %+v", got, want)
	}
}

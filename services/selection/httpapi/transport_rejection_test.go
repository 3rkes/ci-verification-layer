package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

type transportBody1610 struct {
	*strings.Reader
	reads int
	err   error
}

func (b *transportBody1610) Read(p []byte) (int, error) {
	b.reads++
	n, err := b.Reader.Read(p)
	// Deliver the transport error on the same read as the final bytes.
	if n > 0 && b.Len() == 0 && b.err != nil {
		return n, b.err
	}
	return n, err
}

func transportHandler1610(d Decision, calls *atomic.Int32) http.Handler {
	return NewHandler(func(context.Context, Request) (Decision, *float64, error) {
		calls.Add(1)
		cutoff := 0.8
		return d, &cutoff, nil
	})
}

func TestMethodRejectedBeforeBodyRead(t *testing.T) {
	request := fixture(t, "request")
	for _, method := range []string{"GET", "PUT", "PATCH", "DELETE"} {
		t.Run(method, func(t *testing.T) {
			var calls atomic.Int32
			h := transportHandler1610(positive(t), &calls)
			body := &transportBody1610{Reader: strings.NewReader(request)}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(method, "/", body))

			if rec.Code != http.StatusMethodNotAllowed {
				t.Errorf("status = %d, want 405", rec.Code)
			}
			if allow := rec.Header().Values("Allow"); len(allow) != 1 || allow[0] != "POST" {
				t.Errorf("Allow = %q, want POST only", allow)
			}
			if body.reads != 0 || calls.Load() != 0 {
				t.Errorf("reads = %d, selector calls = %d, want both zero", body.reads, calls.Load())
			}
		})
	}
}

func TestFailedReadNeverDispatches(t *testing.T) {
	request := fixture(t, "request")
	want := positive(t)
	for name, payload := range map[string]string{"partial": request[:len(request)/2], "complete": request} {
		t.Run(name, func(t *testing.T) {
			var calls atomic.Int32
			h := transportHandler1610(want, &calls)
			body := &transportBody1610{Reader: strings.NewReader(payload), err: errors.New("private transport error")}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest("POST", "/", body))

			if body.Len() != 0 {
				t.Fatal("handler did not reach the injected error")
			}
			if rec.Code != http.StatusBadRequest || rec.Header().Get("Content-Type") != "text/plain; charset=utf-8" || rec.Body.String() != "run full suite\n" {
				t.Errorf("want plain 400 full-suite guidance only, got %d %q %q", rec.Code, rec.Header().Get("Content-Type"), rec.Body.String())
			}
			if got := calls.Load(); got != 0 {
				t.Fatalf("failed read dispatched %d times", got)
			}

			clean := httptest.NewRecorder()
			h.ServeHTTP(clean, httptest.NewRequest("POST", "/", strings.NewReader(request)))
			if clean.Code != http.StatusOK || calls.Load() != 1 {
				t.Fatalf("clean POST status = %d, calls = %d, want 200 and one call", clean.Code, calls.Load())
			}
			var got Decision
			if err := json.Unmarshal(clean.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if got.FullSuite || got.DecisionID != want.DecisionID {
				t.Errorf("clean POST returned unexpected decision %+v", got)
			}
		})
	}
}

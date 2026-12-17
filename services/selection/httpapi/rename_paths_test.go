package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func postRename1612(t *testing.T, oldPath, path string) (Binding, Decision, []Request) {
	t.Helper()
	raw := []byte(fixture(t, "request"))
	var binding Binding
	if err := json.Unmarshal(raw, &binding); err != nil {
		t.Fatal(err)
	}
	// Use explicit wire keys so swapped Change tags cannot round-trip unnoticed.
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatal(err)
	}
	body["changed_files"] = []map[string]string{{
		"status": "renamed", "old_path": oldPath, "path": path,
	}}
	payload, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}

	answer := positive(t)
	calls := make(chan Request, 2)
	h := NewHandler(func(_ context.Context, r Request) (Decision, *float64, error) {
		select {
		case calls <- r:
		default:
		}
		cutoff := 0.8
		return answer, &cutoff, nil
	})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(payload)))
	if rec.Code != http.StatusOK {
		t.Fatalf("HTTP %d: %s", rec.Code, rec.Body)
	}
	var got Decision
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	var requests []Request
	for len(calls) > 0 {
		requests = append(requests, <-calls)
	}
	return binding, got, requests
}

func TestRenameRejectsUnsafeEndpoints(t *testing.T) {
	for name, unsafe := range map[string]string{
		"drive_absolute":  "C:/src/cart.py",
		"drive_relative":  "d:cart.py",
		"backslash":       "src\\cart.py",
		"absolute":        "/src/cart.py",
		"empty_component": "src//cart.py",
		"trailing_slash":  "src/cart/",
		"empty":           "",
		"dot":             "src/./cart.py",
		"parent":          "src/../cart.py",
	} {
		for _, field := range []string{"path", "old_path"} {
			t.Run(field+"/"+name, func(t *testing.T) {
				oldPath, path := "src/basket.py", "src/cart.py"
				if field == "path" {
					path = unsafe
				} else {
					oldPath = unsafe
				}
				binding, got, calls := postRename1612(t, oldPath, path)
				if len(calls) != 0 {
					t.Errorf("selector called %d times, want zero", len(calls))
				}
				if got.Binding != binding || !got.FullSuite || got.FallbackReason != "invalid_data" ||
					got.Selected == nil || len(got.Selected) != 0 || got.Skipped == nil || len(got.Skipped) != 0 {
					t.Fatalf("want bound invalid_data fallback with empty arrays, got %+v", got)
				}
			})
		}
	}
}

func TestRenamePreservesSafeEndpoints(t *testing.T) {
	for name, want := range map[string]Change{
		"spaces":       {Status: "renamed", OldPath: "old dir/my basket.py", Path: "new dir/my cart.py"},
		"unicode":      {Status: "renamed", OldPath: "café/籠.py", Path: "商品/カート.py"},
		"dot_prefixed": {Status: "renamed", OldPath: ".old/src/.basket.py", Path: "src/.new/.cart.py"},
	} {
		t.Run(name, func(t *testing.T) {
			_, got, calls := postRename1612(t, want.OldPath, want.Path)
			if len(calls) != 1 {
				t.Fatalf("selector called %d times, want one", len(calls))
			}
			if changes := calls[0].ChangedFiles; len(changes) != 1 || changes[0] != want {
				t.Fatalf("selector received %+v, want [%+v]", changes, want)
			}
			if got.FullSuite || got.FallbackReason != "" {
				t.Fatalf("unexpected fallback: %+v", got)
			}
		})
	}
}

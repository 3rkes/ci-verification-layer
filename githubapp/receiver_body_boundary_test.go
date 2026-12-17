package githubapp

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type fragmentedBody struct {
	*bytes.Reader
	finalErr error
}

func (b fragmentedBody) Read(p []byte) (int, error) {
	n, err := b.Reader.Read(p[:min(len(p), 4093)])
	if n > 0 && b.Len() == 0 && b.finalErr != nil {
		// Deliver the last signed bytes and the read error together.
		return n, b.finalErr
	}
	return n, err
}

func TestReceiverFragmentedBodyBoundary(t *testing.T) {
	const limit = 4 << 20
	raw := withAction(t, "testdata/pr.json", "opened")
	want := `{"version":1,"provider":"github","installation":22,"repository":33,"delivery":"` +
		delivery + `","kind":"pull_request","action":"opened","revision":"` + strings.Repeat("a", 40) + `","pr":5}`

	for _, tc := range []struct {
		name     string
		size     int
		finalErr error
		status   int
	}{
		{"one_byte_below", limit - 1, nil, http.StatusNoContent},
		{"exact_limit", limit, nil, http.StatusNoContent},
		{"one_byte_over", limit + 1, nil, http.StatusRequestEntityTooLarge},
		{"interrupted_final_read", limit, io.ErrUnexpectedEOF, http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Trailing JSON whitespace keeps the projection identical at every size.
			body := []byte(raw + strings.Repeat(" ", tc.size-len(raw)))
			r := signed(body, "pull_request")
			r.ContentLength = -1
			r.Body = io.NopCloser(fragmentedBody{bytes.NewReader(body), tc.finalErr})

			var authCalls, emits int
			h, err := NewReceiver([]byte(key), func(ctx context.Context, scope Scope) bool {
				authCalls++
				return allowed(ctx, scope)
			}, func(_ context.Context, wire []byte) error {
				emits++
				if string(wire) != want {
					t.Errorf("unexpected projection (%d bytes)", len(wire))
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.status || w.Body.Len() != 0 {
				t.Errorf("status %d, want %d; response bytes %d, want 0", w.Code, tc.status, w.Body.Len())
			}
			wantCalls := 0
			if tc.status == http.StatusNoContent {
				wantCalls = 1
			}
			if authCalls != wantCalls || emits != wantCalls {
				t.Errorf("authorization calls %d, emissions %d, want %d each", authCalls, emits, wantCalls)
			}
		})
	}
}

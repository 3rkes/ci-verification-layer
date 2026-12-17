package githubapp

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestReceiverKeyOwnership(t *testing.T) {
	body := []byte(withAction(t, "testdata/pr.json", "opened"))
	var lookups, emissions int
	authorize := func(ctx context.Context, scope Scope) bool {
		lookups++
		return allowed(ctx, scope)
	}
	emit := func(context.Context, []byte) error {
		emissions++
		return nil
	}

	// Reuse the same backing array, then overwrite it before either request.
	const firstKey, secondKey = "synthetic-a", "synthetic-b"
	buf := []byte(firstKey)
	first, err := NewReceiver(buf, authorize, emit)
	if err != nil {
		t.Fatal(err)
	}
	copy(buf, secondKey)
	second, err := NewReceiver(buf, authorize, emit)
	if err != nil {
		t.Fatal(err)
	}
	clear(buf)

	for _, tc := range []struct {
		name     string
		receiver http.Handler
		signWith string
		status   int
		calls    int
	}{
		{"first retains original", first, firstKey, 204, 1},
		{"second rejects original", second, firstKey, 401, 0},
		{"second retains replacement", second, secondKey, 204, 1},
		{"first rejects replacement", first, secondKey, 401, 0},
		{"first rejects cleared buffer", first, string(buf), 401, 0},
		{"second rejects cleared buffer", second, string(buf), 401, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lookups, emissions = 0, 0
			req := signed(body, "pull_request")
			mac := hmac.New(sha256.New, []byte(tc.signWith))
			mac.Write(body)
			req.Header.Set("X-Hub-Signature-256", "sha256="+hex.EncodeToString(mac.Sum(nil)))
			rec := httptest.NewRecorder()
			tc.receiver.ServeHTTP(rec, req)
			if rec.Code != tc.status || lookups != tc.calls || emissions != tc.calls {
				t.Fatalf("status, lookups, emissions = %d, %d, %d, want %d, %d, %d",
					rec.Code, lookups, emissions, tc.status, tc.calls, tc.calls)
			}
		})
	}
}

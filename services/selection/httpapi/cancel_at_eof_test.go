package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type completeEOFBody struct {
	data     *strings.Reader
	cancel   context.CancelFunc
	terminal error
	reached  atomic.Bool
}

func (b *completeEOFBody) Read(p []byte) (int, error) {
	n, err := b.data.Read(p)
	if err != io.EOF {
		return n, err
	}
	// strings.Reader delivers the last bytes before this separate read.
	if b.cancel != nil {
		b.cancel()
	}
	b.reached.Store(true)
	return 0, b.terminal
}

// Reads never block. Close can run concurrently without touching the reader.
func (*completeEOFBody) Close() error { return nil }

func TestCancelAtCompleteEOF(t *testing.T) {
	raw := fixture(t, "request")
	var original Binding
	if err := json.Unmarshal([]byte(raw), &original); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name     string
		cancel   bool
		terminal error
		status   int
		calls    int32
	}{
		{"cancel on complete EOF", true, io.EOF, http.StatusOK, 0},
		{"complete without cancellation", false, io.EOF, http.StatusOK, 1},
		{"cancel on incomplete transport", true, io.ErrUnexpectedEOF, http.StatusBadRequest, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			payload := raw
			if tc.terminal == io.ErrUnexpectedEOF {
				payload = raw[:strings.LastIndex(raw, "}")]
			}
			body := &completeEOFBody{data: strings.NewReader(payload), terminal: tc.terminal}
			if tc.cancel {
				body.cancel = cancel
			}
			req := httptest.NewRequest(http.MethodPost, "/", body).WithContext(ctx)
			rec := httptest.NewRecorder()
			var calls atomic.Int32
			subset := positive(t)
			h := NewHandler(func(context.Context, Request) (Decision, *float64, error) {
				calls.Add(1)
				cutoff := 0.8
				return subset, &cutoff, nil
			})
			done := make(chan struct{})
			go func() {
				defer close(done)
				h.ServeHTTP(rec, req)
			}()
			select {
			case <-done:
			case <-time.After(5 * time.Second):
				t.Fatal("handler did not return")
			}

			if !body.reached.Load() || (ctx.Err() == context.Canceled) != tc.cancel {
				t.Fatalf("terminal read = %v, parent error = %v", body.reached.Load(), ctx.Err())
			}
			if got := calls.Load(); got != tc.calls {
				t.Fatalf("selector calls = %d, want %d", got, tc.calls)
			}
			if rec.Code != tc.status {
				t.Fatalf("HTTP %d, want %d: %s", rec.Code, tc.status, rec.Body)
			}
			if tc.status == http.StatusBadRequest {
				if rec.Body.String() != "run full suite\n" {
					t.Fatalf("unexpected transport response %q", rec.Body)
				}
				return
			}

			var got Decision
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			want := positive(t) // Decode independently of the selector's slices and pointers.
			if tc.cancel {
				if got.DecisionID == "" {
					t.Fatal("missing fallback decision ID")
				}
				want = Decision{
					Binding: original, Kind: "response", DecisionID: got.DecisionID,
					FullSuite: true, FallbackReason: "timeout",
					Selected: []Selection{}, Skipped: []Skip{},
				}
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("response = %+v, want %+v", got, want)
			}
		})
	}
}

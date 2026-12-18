package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestLateSelectorCannotReplaceFallback(t *testing.T) {
	body := fixture(t, "request")
	var request Request
	if err := json.Unmarshal([]byte(body), &request); err != nil {
		t.Fatal(err)
	}
	late := positive(t)
	second := positive(t)
	second.DecisionID = "decision-1658"
	cutoff := 0.8
	if !late.valid(request, &cutoff) || late.FullSuite || late.DecisionID == second.DecisionID {
		t.Fatal("expected a valid late subset with a distinct ID")
	}

	entered := make(chan struct{})
	release := make(chan struct{})
	finished := make(chan struct{})
	unblock := sync.OnceFunc(func() { close(release) })
	t.Cleanup(unblock)
	var calls atomic.Int32
	h := NewHandler(func(context.Context, Request) (Decision, *float64, error) {
		if calls.Add(1) == 1 {
			defer close(finished)
			close(entered)
			<-release
			return late, &cutoff, nil
		}
		return second, &cutoff, nil
	})

	wait := func(done <-chan struct{}, event string) {
		t.Helper()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatalf("timed out waiting for %s", event)
		}
	}
	serve := func(ctx context.Context) (*httptest.ResponseRecorder, <-chan struct{}) {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)).WithContext(ctx)
		done := make(chan struct{})
		go func() {
			defer close(done)
			h.ServeHTTP(rec, req)
		}()
		return rec, done
	}
	read := func(rec *httptest.ResponseRecorder) Decision {
		t.Helper()
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		var d Decision
		if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil {
			t.Fatalf("expected exactly one JSON response: %v", err)
		}
		return d
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	firstRec, firstDone := serve(ctx)
	wait(entered, "first selector entry")
	cancel()
	wait(firstDone, "fallback before selector release")
	firstBody := firstRec.Body.String()
	fallback := read(firstRec)
	want := Decision{
		Binding: request.Binding, Kind: "response", DecisionID: fallback.DecisionID,
		FullSuite: true, FallbackReason: "timeout", Selected: []Selection{}, Skipped: []Skip{},
	}
	if fallback.DecisionID == "" || fallback.DecisionID == late.DecisionID ||
		fallback.DecisionID == second.DecisionID || !reflect.DeepEqual(fallback, want) {
		t.Fatalf("unexpected timeout response: %+v", fallback)
	}

	secondRec, secondDone := serve(context.Background())
	wait(secondDone, "second response while first selector is blocked")
	secondBody := secondRec.Body.String()
	if got := read(secondRec); !reflect.DeepEqual(got, second) {
		t.Fatalf("second response = %+v, want %+v", got, second)
	}

	unblock()
	wait(finished, "late selector completion")
	if calls.Load() != 2 || firstRec.Code != http.StatusOK || secondRec.Code != http.StatusOK ||
		firstRec.Body.String() != firstBody || secondRec.Body.String() != secondBody {
		t.Fatalf("after late return: calls=%d, first=%d %q, second=%d %q",
			calls.Load(), firstRec.Code, firstRec.Body, secondRec.Code, secondRec.Body)
	}
}

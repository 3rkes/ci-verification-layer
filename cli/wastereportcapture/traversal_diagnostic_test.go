package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"testing"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

type missingDiagnosticPage struct {
	replay
	cancel context.CancelFunc
}

func (f *missingDiagnosticPage) RoundTrip(*http.Request) (*http.Response, error) {
	f.calls++
	if f.cancel != nil {
		f.cancel()
	}
	return nil, errors.New("private transport detail\nhttps://history.invalid/raw")
}

func TestTraversalDiagnostics(t *testing.T) {
	reject := func(t *testing.T, source captureReplay, want string) {
		t.Helper()
		var out countedOutput
		err := runCapture(context.Background(), &out, source)
		if err == nil || err.Error() != want || out.writes != 0 {
			t.Fatalf("got %v and %d writes, want %q and zero writes", err, out.writes, want)
		}
	}
	t.Run("final_403", func(t *testing.T) {
		reject(t, &unavailableTailReplay{status: http.StatusForbidden}, "capture rejected: unexpected reader reason limited_or_denied")
	})
	t.Run("absent_first_page", func(t *testing.T) {
		reject(t, &missingDiagnosticPage{}, "capture rejected: expected four reader calls")
	})
	t.Run("count_disagreement", func(t *testing.T) {
		reject(t, &countDisagreementReplay{reported: 5}, "capture rejected: reader and replay call counts disagree")
	})
	t.Run("repaired_interval_budget", func(t *testing.T) {
		reject(t, &cleanGateReplay{t: t, repair: true}, "capture rejected: unexpected reader reason budget")
	})

	t.Run("cancellation_first", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		var out countedOutput
		err := runCapture(ctx, &out, &missingDiagnosticPage{cancel: cancel})
		if err != context.Canceled || out.writes != 0 {
			t.Fatalf("got %v and %d writes", err, out.writes)
		}
	})

	t.Run("baseline", func(t *testing.T) {
		var out countedOutput
		if err := runCapture(context.Background(), &out, new(replay)); err != nil {
			t.Fatal(err)
		}
		// Stock JSON including the encoder's trailing newline before diagnostics.
		const want = "1273ba206158624c7fe180f99a7117ba996ac3c52ce2b48b6ced2fe09f97ba65"
		if got := fmt.Sprintf("%x", sha256.Sum256(out.buffer.Bytes())); got != want {
			t.Fatalf("baseline SHA-256 = %s, want %s", got, want)
		}
	})
}

func TestTraversalReasonBounds(t *testing.T) {
	for _, tc := range []struct {
		result history.Result
		want   string
	}{
		{history.Result{Calls: 4, Complete: true}, "capture rejected: expected an incomplete traversal"},
		{history.Result{Calls: 4, Reason: "budget\nprivate input"}, "capture rejected: unexpected reader reason"},
		{history.Result{Calls: 4, Reason: "missing_page"}, "capture rejected: unexpected reader reason"},
	} {
		if err := checkTraversal(tc.result, 4); err == nil || err.Error() != tc.want {
			t.Errorf("got %v, want %q", err, tc.want)
		}
	}
}

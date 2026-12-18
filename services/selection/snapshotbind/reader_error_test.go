package snapshotbind

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/3rkes/ci-verification-layer/services/selection/httpapi"
)

func TestResolveReaderErrorPrecedence(t *testing.T) {
	measured := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	now := func() time.Time { return measured.Add(time.Minute) }
	binding := httpapi.Binding{
		Version: "selection.v1", Repo: "team/toy", Runner: "go", InventoryID: "suite",
		BaseSHA: strings.Repeat("a", 40), HeadSHA: strings.Repeat("b", 40),
	}
	req := httpapi.Request{Binding: binding, Inventory: []string{"covered"}}
	payload := Payload{Binding: binding, Run: "full-11", Attempt: 2, Measured: measured,
		Rows: []Row{{TestID: "covered", Paths: []string{"toy.go"}}},
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	readErr := errors.New("snapshot read failed")
	for _, tc := range []struct {
		name             string
		data             []byte
		err              error
		cancelDuringRead bool
		nilReader        bool
		reason           string
	}{
		{name: "error without bytes", err: readErr, reason: "missing_evidence"},
		{name: "error with valid bytes", data: raw, err: readErr, reason: "missing_evidence"},
		{name: "error before decode", data: []byte("{"), err: readErr, reason: "missing_evidence"},
		{name: "cancellation beats error", data: raw, err: readErr, cancelDuringRead: true, reason: "timeout"},
		{name: "nil reader", data: raw, nilReader: true, reason: "missing_evidence"},
		{name: "successful recovery", data: raw},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Match even malformed bytes so a digest mismatch cannot mask error precedence.
			reg := Registration{Binding: binding, Inventory: []string{"covered"}, Run: payload.Run,
				Attempt: payload.Attempt, Measured: measured, Digest: sha256.Sum256(tc.data)}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			reads := 0
			read := func(context.Context, Registration) ([]byte, error) {
				reads++
				if tc.cancelDuringRead {
					cancel()
				}
				return tc.data, tc.err
			}
			wantReads := 1
			if tc.nilReader {
				read = nil
				wantReads = 0
			}
			got := Resolve(ctx, req, []Registration{reg}, read, now, time.Hour)
			if reads != wantReads {
				t.Fatalf("reads = %d, want %d", reads, wantReads)
			}
			if tc.reason == "" {
				if got.Fallback != nil || !reflect.DeepEqual(got.Rows, payload.Rows) {
					t.Fatalf("recovery = %+v, want rows %v without fallback", got, payload.Rows)
				}
				return
			}
			want := &httpapi.Decision{Binding: binding, Kind: "response", DecisionID: "offline-snapshot-fallback",
				FullSuite: true, FallbackReason: tc.reason, Selected: []httpapi.Selection{}, Skipped: []httpapi.Skip{}}
			if len(got.Rows) != 0 || !reflect.DeepEqual(got.Fallback, want) {
				t.Fatalf("rows = %v, fallback = %+v, want no rows and %+v", got.Rows, got.Fallback, want)
			}
		})
	}
}

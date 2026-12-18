package snapshotbind

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/3rkes/ci-verification-layer/services/selection/httpapi"
)

func TestResolveReaderInventoryIsolation(t *testing.T) {
	for _, tc := range []struct {
		name     string
		firstErr error
	}{
		{"success", nil},
		{"reader_error", errors.New("synthetic read failure")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clock := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
			now := func() time.Time { return clock }
			binding := httpapi.Binding{Version: "selection.v1", Repo: "team/toy", BaseSHA: strings.Repeat("a", 40), HeadSHA: strings.Repeat("b", 40), Runner: "go", InventoryID: "suite"}
			wantReq := httpapi.Request{Binding: binding, Inventory: []string{"covered", "empty"}}
			req := wantReq
			req.Inventory = slices.Clone(wantReq.Inventory)
			payload := Payload{Binding: binding, Run: "full-11", Attempt: 2, Measured: clock, Rows: []Row{{"covered", []string{"toy.go"}}, {"empty", []string{}}}}
			raw, err := json.Marshal(payload)
			if err != nil {
				t.Fatal(err)
			}
			wantInventory := []string{"empty", "covered"}
			records := []Registration{{Binding: binding, Inventory: slices.Clone(wantInventory), Run: payload.Run, Attempt: payload.Attempt, Measured: clock, Digest: sha256.Sum256(raw)}}

			checkInputs := func() {
				t.Helper()
				if !slices.Equal(records[0].Inventory, wantInventory) {
					t.Fatalf("registered inventory changed to %q", records[0].Inventory)
				}
				if !reflect.DeepEqual(req, wantReq) {
					t.Fatalf("request changed to %+v", req)
				}
			}
			for attempt := 1; attempt <= 2; attempt++ {
				reads := 0
				failRead := attempt == 1 && tc.firstErr != nil
				read := func(_ context.Context, key Registration) ([]byte, error) {
					reads++
					if !slices.Equal(key.Inventory, wantInventory) {
						t.Fatalf("resolve %d: reader got %q, want %q", attempt, key.Inventory, wantInventory)
					}
					key.Inventory[0], key.Inventory[1] = "changed", "other"
					checkInputs()
					if failRead {
						return nil, tc.firstErr
					}
					return raw, nil
				}
				got := Resolve(context.Background(), req, records, read, now, time.Hour)
				checkInputs()
				if reads != 1 {
					t.Fatalf("resolve %d: got %d reads, want 1", attempt, reads)
				}
				if failRead {
					if got.Rows != nil || got.Fallback == nil || !got.Fallback.FullSuite || got.Fallback.FallbackReason != "missing_evidence" {
						t.Fatalf("reader error: rows=%v fallback=%+v", got.Rows, got.Fallback)
					}
				} else if got.Fallback != nil || !reflect.DeepEqual(got.Rows, payload.Rows) {
					t.Fatalf("resolve %d: rows=%v fallback=%+v, want rows %v", attempt, got.Rows, got.Fallback, payload.Rows)
				}
			}
		})
	}
}

package snapshotbind

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/3rkes/ci-verification-layer/services/selection/httpapi"
)

func TestTrustedSnapshotBinding(t *testing.T) {
	for _, name := range []string{"measured-empty", "missing", "duplicate", "wrong-repo", "wrong-head", "wrong-runner", "wrong-inventory-id", "same-size-inventory", "duplicate-inventory", "duplicate-request-inventory", "revoked", "stale", "exact-expiry", "one-nanosecond-inside", "nil-clock", "zero-clock", "exact-expiry-during-read", "future", "missing-run", "missing-attempt", "missing-digest", "missing-time", "deadline", "cancel-during-read", "expires-during-read", "changed-bytes", "wrong-run", "wrong-attempt", "wrong-measurement", "wrong-payload-head", "unknown-row", "duplicate-row", "unmeasured"} {
		t.Run(name, func(t *testing.T) {
			clock := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
			req := httpapi.Request{Binding: httpapi.Binding{Version: "selection.v1", Repo: "team/toy", BaseSHA: strings.Repeat("a", 40), HeadSHA: strings.Repeat("b", 40), Runner: "go", InventoryID: "suite"}, Inventory: []string{"covered", "empty"}}
			reg := Registration{Binding: req.Binding, Inventory: []string{"empty", "covered"}, Run: "full-11", Attempt: 2, Measured: clock}
			p := Payload{Binding: req.Binding, Run: "full-11", Attempt: 2, Measured: clock, Rows: []Row{{"covered", []string{"toy.go"}}, {"empty", []string{}}}}
			switch name {
			case "wrong-run":
				p.Run = "another"
			case "wrong-attempt":
				p.Attempt++
			case "wrong-measurement":
				p.Measured = p.Measured.Add(time.Second)
			case "wrong-payload-head":
				p.HeadSHA = req.BaseSHA
			case "unknown-row":
				p.Rows[1].TestID = "other"
			case "duplicate-row":
				p.Rows[1].TestID = "covered"
			case "unmeasured":
				p.Rows[1].Paths = nil
			}
			raw, err := json.Marshal(p)
			if err != nil {
				t.Fatal(err)
			}
			reg.Digest = sha256.Sum256(raw)
			records := []Registration{reg}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			now := func() time.Time { return clock }
			wantReads := 0
			switch name {
			case "missing":
				records = nil
			case "duplicate":
				records = append(records, reg)
			case "wrong-repo":
				records[0].Repo = "team/other"
			case "wrong-head":
				records[0].HeadSHA = req.BaseSHA
			case "wrong-runner":
				records[0].Runner = "pytest"
			case "wrong-inventory-id":
				records[0].InventoryID = "another"
			case "same-size-inventory":
				records[0].Inventory = []string{"empty", "other"}
			case "duplicate-inventory":
				records[0].Inventory = []string{"empty", "empty"}
			case "duplicate-request-inventory":
				req.Inventory = []string{"covered", "covered"}
				records[0].Inventory = []string{"covered", "empty"}
			case "revoked":
				records[0].Revoked = true
			case "exact-expiry":
				clock = clock.Add(time.Hour)
			case "one-nanosecond-inside":
				clock = clock.Add(time.Hour - time.Nanosecond)
				wantReads = 1
			case "nil-clock":
				now = nil
			case "zero-clock":
				clock = time.Time{}
			case "stale":
				clock = clock.Add(time.Hour + 1)
			case "future":
				clock = clock.Add(-time.Second)
			case "missing-run":
				records[0].Run = ""
			case "missing-attempt":
				records[0].Attempt = 0
			case "missing-digest":
				records[0].Digest = [32]byte{}
			case "missing-time":
				records[0].Measured = time.Time{}
			case "deadline":
				var stop context.CancelFunc
				ctx, stop = context.WithDeadline(ctx, time.Now().Add(-time.Second))
				defer stop()
			default:
				wantReads = 1
			}
			reads := 0
			got := Resolve(ctx, req, records, func(_ context.Context, key Registration) ([]byte, error) {
				reads++
				if !reflect.DeepEqual(key, reg) {
					t.Fatal("reader did not receive full trusted registration")
				}
				switch name {
				case "cancel-during-read":
					cancel()
				case "exact-expiry-during-read":
					clock = clock.Add(time.Hour)
				case "expires-during-read":
					clock = clock.Add(2 * time.Hour)
				case "changed-bytes":
					return append(raw, ' '), nil
				}
				return raw, nil
			}, now, time.Hour)
			if reads != wantReads {
				t.Fatalf("read count %d, want %d", reads, wantReads)
			}
			if name == "measured-empty" || name == "one-nanosecond-inside" {
				if got.Fallback != nil || !reflect.DeepEqual(got.Rows, p.Rows) {
					t.Fatalf("lost evidence: %+v", got)
				}
				return
			}
			d := got.Fallback
			if d == nil || !d.FullSuite || d.Binding != req.Binding || len(d.Selected) != 0 || len(d.Skipped) != 0 || d.FallbackReason == "" || got.Rows != nil {
				t.Fatalf("unsafe fallback: %+v", got)
			}
			if name == "duplicate-request-inventory" && d.FallbackReason != "missing_evidence" {
				t.Fatalf("wrong inventory fallback: %s", d.FallbackReason)
			}
			if (name == "deadline" || name == "cancel-during-read") && d.FallbackReason != "timeout" {
				t.Fatalf("wrong deadline reason: %s", d.FallbackReason)
			}
		})
	}
}

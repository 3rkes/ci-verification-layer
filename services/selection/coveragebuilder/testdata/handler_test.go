// Offline integration fixture. In a detached checkout of this PR, run:
//
//	git restore --source=6940dde74a7cd0442d416f855b45fa679d8a1803 --worktree -- services/selection/service
//	cd services/selection
//	cp coveragebuilder/testdata/handler_test.go coveragebuilder/handler_test.go
//	go test -race -count=1 -v ./coveragebuilder -run TestPinnedHandler
//
// The checkout must already contain the pinned commit. Only this temporary copy
// imports #104. The service and HTTP handler execute without modifications.
package coveragebuilder

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/3rkes/ci-verification-layer/services/selection/coverageinput"
	"github.com/3rkes/ci-verification-layer/services/selection/httpapi"
	"github.com/3rkes/ci-verification-layer/services/selection/reasonevidence"
	"github.com/3rkes/ci-verification-layer/services/selection/service"
)

type countingStore struct {
	calls atomic.Int32
	store reasonevidence.Memory
}

func (s *countingStore) Save(id reasonevidence.DecisionID, ids []reasonevidence.TestID, r map[reasonevidence.TestID]reasonevidence.Reason) error {
	s.calls.Add(1)
	return s.store.Save(id, ids, r)
}

func TestPinnedHandler(t *testing.T) {
	l, producer, events := localFixture(t)
	// Collection metadata and request inventory originate outside the object store.
	measuredAt := time.Now().Add(-time.Minute)
	b := httpapi.Binding{Version: "selection.v1", Repo: "fixture/unit", BaseSHA: strings.Repeat("b", 40), HeadSHA: strings.Repeat("a", 40), Runner: "pytest", InventoryID: "suite"}
	request := httpapi.Request{Binding: b, Kind: "request", Inventory: []string{"empty", "tests/t.py::test_case[a b]"}, ChangedFiles: []httpapi.Change{{Status: "modified", Path: "src/a"}}}
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	ref, err := l.Save(context.Background(), producer, events)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(l.filename(ref))
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"complete", "wrong-run", "wrong-attempt", "foreign-inventory", "stale", "short-stall", "default-stall"} {
		t.Run(mode, func(t *testing.T) {
			expected := coverageinput.FullRun{Binding: coverageinput.Binding{Repo: b.Repo, Head: b.HeadSHA, Runner: b.Runner, Run: "full", Attempt: "1"}, InventoryID: b.InventoryID, Inventory: []string{"empty", "tests/t.py::test_case[a b]"}, Complete: true, CoverageComplete: true}
			m := Measurement{ref, measuredAt}
			switch mode {
			case "wrong-run":
				expected.Run = "other"
			case "wrong-attempt":
				expected.Attempt = "2"
			case "foreign-inventory":
				expected.Inventory[0] = "other"
			case "stale":
				m.MeasuredAt = measuredAt.Add(-2 * time.Hour)
			}
			stall := strings.HasSuffix(mode, "-stall")
			ctx := context.Background()
			if mode == "short-stall" {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, 250*time.Millisecond)
				defer cancel()
			}
			reasons := new(countingStore)
			var shared context.Context
			var p *prefixReader
			var forwarded atomic.Int32
			result := make(chan LocalResult, 1)
			score := 1.0
			deps := service.Dependencies{Reasons: reasons,
				Safety: func(c context.Context, r httpapi.Request) (service.Safety, error) {
					shared = c
					return service.Safety{Binding: r.Binding, Changes: r.ChangedFiles, Allow: true, Required: []string{}}, nil
				},
				Policy: func(c context.Context, b httpapi.Binding) (service.Policy, error) {
					if c != shared {
						t.Error("policy lost request context")
					}
					return service.Policy{Binding: b, Cutoff: &score, Confidence: &score}, nil
				},
				Snapshot: func(c context.Context, key httpapi.Binding) (service.Snapshot, error) {
					if c != shared || key != b {
						t.Error("snapshot lost request context or binding")
					}
					open := l.open
					if stall {
						open = func(Reference, int) (io.ReadCloser, error) {
							p = &prefixReader{prefix: data[:17], ctx: c, closed: make(chan struct{})}
							return p, nil
						}
					}
					v := l.read(c, m, expected, time.Hour, localBytes, open)
					defer func() { result <- v }()
					if v.FullSuite {
						return service.Snapshot{}, c.Err()
					}
					forwarded.Add(1)
					return service.Snapshot{Binding: key, Coverage: v.Evidence, ImportsComplete: true, Imports: map[string][]string{}}, nil
				}}
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body)).WithContext(ctx)
			start := time.Now()
			service.NewHandler(deps).ServeHTTP(w, req)
			returned := time.Now()
			var d httpapi.Decision
			if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &d) != nil || d.Binding != b {
				t.Fatal(w.Code, w.Body.String())
			}
			var v LocalResult
			select {
			case v = <-result:
			case <-time.After(time.Second):
				t.Fatal("provider failed to finish")
			}
			if mode == "complete" {
				if d.FullSuite || len(d.Selected) != 2 || d.Selected[0].TestID != "empty" || d.Selected[1].TestID != request.Inventory[1] || len(d.Skipped) != 0 || reasons.calls.Load() != 1 || forwarded.Load() != 1 || !bytes.Equal(v.Payload, data) || len(v.Evidence.Tests) != 2 || v.Evidence.Tests[0].ID != "empty" || v.Evidence.Tests[0].Coverage == nil || len(v.Evidence.Tests[0].Coverage) != 0 {
					t.Fatal(d, v)
				}
				return
			}
			if !reflect.DeepEqual(v, LocalResult{FullSuite: true}) || !d.FullSuite || len(d.Selected)+len(d.Skipped) != 0 || reasons.calls.Load() != 0 || forwarded.Load() != 0 {
				t.Fatal(d, v)
			}
			if stall {
				deadline, ok := shared.Deadline()
				if !ok {
					t.Fatal("missing deadline")
				}
				if mode == "short-stall" {
					parent, _ := ctx.Deadline()
					if !deadline.Equal(parent) {
						t.Fatal("caller deadline replaced")
					}
				} else if budget := deadline.Sub(start); budget < 3*time.Second || budget > 3100*time.Millisecond {
					t.Fatal("unexpected handler budget", budget)
				}
				if p == nil || p.consumed != 17 || !p.liveAtStall || shared.Err() != context.DeadlineExceeded || returned.Before(deadline) || returned.Sub(deadline) > 500*time.Millisecond || d.FallbackReason != "timeout" {
					t.Fatal("invalid stall or timeout", d)
				}
				t.Logf("prefix=%d live-at-stall=%t deadline=%s HTTP=%d fallback=%s forwarded=%d reason-writes=%d", p.consumed, p.liveAtStall, deadline.Sub(start), w.Code, d.FallbackReason, forwarded.Load(), reasons.calls.Load())
			}
		})
	}
}

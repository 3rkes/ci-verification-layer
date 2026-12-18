package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/3rkes/ci-verification-layer/services/selection/coverageinput"
	"github.com/3rkes/ci-verification-layer/services/selection/httpapi"
	"github.com/3rkes/ci-verification-layer/services/selection/reasonevidence"
)

func fixture(runner string) (httpapi.Request, Dependencies) {
	b := httpapi.Binding{Version: "selection.v1", Repo: "fixture", BaseSHA: strings.Repeat("a", 40),
		HeadSHA: strings.Repeat("b", 40), Runner: runner, InventoryID: "fixture-inventory"}
	r := httpapi.Request{Binding: b, Kind: "request", Inventory: []string{"direct", "required", "omitted"},
		ChangedFiles: []httpapi.Change{{Status: "modified", Path: "changed"}}}
	score := 0.9
	deps := Dependencies{
		Snapshot: func(context.Context, httpapi.Binding) (Snapshot, error) {
			return Snapshot{Binding: b, ImportsComplete: true, Imports: map[string][]string{},
				Coverage: coverageinput.Evidence{Binding: coverageinput.Binding{Repo: b.Repo, Head: b.HeadSHA,
					Runner: runner, Run: "run", Attempt: "attempt"}, Usable: true, InventoryID: b.InventoryID,
					Tests: []coverageinput.Test{{ID: "direct", Coverage: []string{"changed"}},
						{ID: "required", Coverage: []string{"other"}}, {ID: "omitted", Coverage: []string{"other"}}}}}, nil
		},
		Safety: func(context.Context, httpapi.Request) (Safety, error) {
			return Safety{Binding: b, Changes: r.ChangedFiles, Allow: true, Required: []string{"required"}}, nil
		},
		Policy: func(context.Context, httpapi.Binding) (Policy, error) {
			return Policy{Binding: b, Cutoff: &score, Confidence: &score}, nil
		},
		Reasons: &reasonevidence.Memory{},
	}
	return r, deps
}

func encode(t *testing.T, r httpapi.Request) []byte {
	t.Helper()
	body, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func post(ctx context.Context, h http.Handler, body []byte) (httpapi.Decision, bool) {
	req := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body)).WithContext(ctx)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	var d httpapi.Decision
	err := json.Unmarshal(w.Body.Bytes(), &d)
	return d, w.Code == http.StatusOK && err == nil
}

func TestRunnerDecision(t *testing.T) {
	for runner, kind := range map[string]string{"pytest": "pytest_nodeid", "go": "go_test", "jest": "jest_test", "vitest": "vitest_test"} {
		r, deps := fixture(runner)
		d, ok := post(context.Background(), NewHandler(deps), encode(t, r))
		if !ok || d.Binding != r.Binding || d.FullSuite || !slices.Equal(d.Selected, []httpapi.Selection{
			{Kind: kind, TestID: "direct"}, {Kind: kind, TestID: "required"},
		}) || len(d.Skipped) != 1 || d.Skipped[0].TestID != "omitted" {
			t.Fatalf("%s: %+v", runner, d)
		}
		reason, err := deps.Reasons.(*reasonevidence.Memory).Lookup(reasonevidence.DecisionID(d.DecisionID), "omitted")
		if err != nil || reason.Rule != reasonevidence.OutsideGraph || reason.Rule != d.Skipped[0].Reason.Rule {
			t.Fatalf("stored reason: %v %v", reason, err)
		}
	}
}

type brokenStore struct{}

func (brokenStore) Save(reasonevidence.DecisionID, []reasonevidence.TestID, map[reasonevidence.TestID]reasonevidence.Reason) error {
	return errors.New("fixture save failure")
}

func TestFallback(t *testing.T) {
	for _, tc := range []string{"defaults", "missing policy", "low confidence", "stale snapshot", "incomplete coverage", "wrong inventory", "unsafe", "save error", "deadline"} {
		t.Run(tc, func(t *testing.T) {
			r, deps := fixture("go")
			switch tc {
			case "defaults":
				deps = Dependencies{}
			case "missing policy":
				deps.Policy = nil
			case "low confidence":
				p, _ := deps.Policy(context.Background(), r.Binding)
				v := 0.1
				p.Confidence = &v
				deps.Policy = func(context.Context, httpapi.Binding) (Policy, error) { return p, nil }
			case "stale snapshot", "incomplete coverage", "wrong inventory":
				s, _ := deps.Snapshot(context.Background(), r.Binding)
				switch tc {
				case "stale snapshot":
					s.Binding.BaseSHA = r.HeadSHA
				case "incomplete coverage":
					s.Coverage.Tests[0].Coverage = nil
				case "wrong inventory":
					s.Coverage.Tests[0].ID = "foreign"
				}
				deps.Snapshot = func(context.Context, httpapi.Binding) (Snapshot, error) { return s, nil }
			case "unsafe":
				s, _ := deps.Safety(context.Background(), r)
				s.Allow = false
				deps.Safety = func(context.Context, httpapi.Request) (Safety, error) { return s, nil }
			case "save error":
				deps.Reasons = brokenStore{}
			case "deadline":
				deps.Safety = func(ctx context.Context, _ httpapi.Request) (Safety, error) {
					<-ctx.Done()
					return Safety{}, ctx.Err()
				}
			}
			start := time.Now()
			d, ok := post(context.Background(), NewHandler(deps), encode(t, r))
			if !ok || !d.FullSuite || d.Binding != r.Binding || d.FallbackReason == "" || len(d.Selected)+len(d.Skipped) != 0 {
				t.Fatalf("fallback: %+v", d)
			}
			if tc == "deadline" && (d.FallbackReason != "timeout" || time.Since(start) > 3500*time.Millisecond) {
				t.Fatal("handler missed deadline")
			}
		})
	}
}

func TestFixtureLoad(t *testing.T) {
	const workers, perWorker = 4, 64
	r, deps := fixture("go")
	body := encode(t, r)
	h := NewHandler(deps)
	var wg sync.WaitGroup
	var times [workers * perWorker]time.Duration
	var failures [workers]int
	for worker := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range perWorker {
				start := time.Now()
				d, ok := post(context.Background(), h, body)
				times[worker*perWorker+i] = time.Since(start)
				if !ok || d.Binding != r.Binding || d.FullSuite || len(d.Selected) != 2 || len(d.Skipped) != 1 {
					failures[worker]++
				}
			}
		}()
	}
	wg.Wait()
	slices.Sort(times[:])
	p95 := times[(95*len(times)+99)/100-1]
	total := 0
	for _, n := range failures {
		total += n
	}
	t.Logf("samples=%d bytes=%d inventory=3 changes=1 coverage_paths=2 concurrency=%d p95=%s failures=%d", len(times), len(body), workers, p95, total)
	if total != 0 || p95 >= time.Second {
		t.Fail()
	}
}

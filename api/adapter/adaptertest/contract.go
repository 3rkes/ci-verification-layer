// Package adaptertest exercises the public CI interface using provider-level fixtures.
package adaptertest

import (
	"context"
	"encoding/json"
	a "github.com/3rkes/ci-verification-layer/api/adapter"
	"slices"
	"testing"
	"time"
)

// Pages are served independently. More on the last supplied page simulates a lost page.
type Page struct {
	Change          a.Change
	Files           []a.File
	More, Truncated bool
}
type Candidate struct {
	Attempt    a.Attempt
	WorkflowID string
	Scheduled  bool
	Start      time.Time
}
type Check struct {
	App     string
	Summary a.Summary
}

// Controls configure a fake provider behind the adapter under test. Pages invokes
// the hook with the actual outgoing request context after each successful page.
type Fixture struct {
	CI                    a.CI
	Decision              a.Decision
	Target                a.Target
	Attempt               a.Attempt
	App                   string
	Pages                 func([]Page, func(context.Context))
	Candidates            func([]Candidate)
	Results               func([]json.RawMessage, bool, bool) // records, delivery complete, terminal full-suite proof
	SeedCheck             func(Check)
	Checks                func() []Check
	LoseNextWriteResponse func()
	Writes                func() int // all provider mutations, including attempted dispatch
}

func Run(t *testing.T, f Fixture) {
	t.Helper()
	t.Run("comparison", func(t *testing.T) { diffCases(t, f) })
	t.Run("check publication", func(t *testing.T) { checkCases(t, f) })
	t.Run("nightly observation and results", func(t *testing.T) { runCases(t, f) })
}

func diffCases(t *testing.T, f Fixture) {
	c := f.Decision.Change
	first := Page{Change: c, More: true, Files: []a.File{{Status: "modified", Path: "src/a"}}}
	last := Page{Change: c, Files: []a.File{{Status: "renamed", OldPath: "old", Path: "new"}}}
	badBase, badHead := last, last
	badBase.Change.BaseSHA = c.HeadSHA
	badHead.Change.HeadSHA = c.BaseSHA
	for _, tc := range []struct {
		name          string
		pages         []Page
		cancel, valid bool
	}{
		{"both pages", []Page{first, last}, false, true},
		{"verified empty", []Page{{Change: c, Files: []a.File{}}}, false, true},
		{"missing rename source", []Page{first, {Change: c, Files: []a.File{{Status: "renamed", Path: "new"}}}}, false, false},
		{"changed base", []Page{first, badBase}, false, false}, {"changed head", []Page{first, badHead}, false, false},
		{"missing page", []Page{first}, false, false}, {"truncated", []Page{{Change: c, Truncated: true}}, false, false},
		{"cancel after first page", []Page{first, last}, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, stop := context.WithTimeout(context.Background(), 3*time.Second)
			defer stop()
			deadline, _ := ctx.Deadline()
			reads := 0
			f.Pages(tc.pages, func(request context.Context) {
				reads++
				d, ok := request.Deadline()
				if !ok || !d.Equal(deadline) {
					t.Error("page lost original deadline")
				}
				if tc.cancel {
					stop()
				}
			})
			diff, err := f.CI.ReadDiff(ctx, c)
			if diff.Usable(ctx, c, err) != tc.valid {
				t.Fatalf("unexpected eligibility: %+v %v", diff, err)
			}
			if tc.cancel && (reads != 1 || diff.Complete) {
				t.Fatal("continued after cancellation")
			}
			if tc.valid {
				var want []a.File
				for _, p := range tc.pages {
					want = append(want, p.Files...)
				}
				if reads != len(tc.pages) || !slices.Equal(diff.Files, want) {
					t.Fatal("missing page or changed path")
				}
			}
		})
	}
}

func checkCases(t *testing.T, f Fixture) {
	ctx := context.Background()
	complete := a.Summary{Decision: f.Decision, Inventory: 2, Selected: 1, ObservedMisses: 1, ComparisonComplete: true}
	partial := complete
	partial.ComparisonComplete = false
	partial.ObservedMisses = 0
	foreign := Check{App: "other-app", Summary: partial}
	f.SeedCheck(foreign)
	f.LoseNextWriteResponse()
	// The adapter may reconcile the ambiguous write internally.
	_ = f.CI.ReportCheckSummary(ctx, partial)
	if got := f.Checks(); len(got) != 2 || !slices.Contains(got, Check{f.App, partial}) || !slices.Contains(got, foreign) {
		t.Fatal("ambiguous write did not persist the advisory on our own check")
	}
	start := make(chan struct{})
	done := make(chan error, 2)
	for range 2 {
		go func() { <-start; done <- f.CI.ReportCheckSummary(ctx, complete) }()
	}
	close(start)
	for range 2 {
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	}
	_ = f.CI.ReportCheckSummary(ctx, partial)
	for _, mutate := range []func(*a.Decision){func(d *a.Decision) { d.Change.HeadSHA = d.Change.BaseSHA }, func(d *a.Decision) { d.InventoryID += "other" }} {
		conflict := complete
		mutate(&conflict.Decision)
		if f.CI.ReportCheckSummary(ctx, conflict) == nil {
			t.Fatal("accepted conflicting immutable binding")
		}
	}
	got := f.Checks()
	if len(got) != 2 || !slices.Contains(got, foreign) || !slices.Contains(got, Check{f.App, complete}) {
		t.Fatalf("lost, overwritten or duplicated check: %+v", got)
	}
}

func runCases(t *testing.T, f Fixture) {
	ctx := context.Background()
	writes := f.Writes()
	defer func() {
		if f.Writes() != writes {
			t.Error("read method mutated provider")
		}
	}()
	valid := Candidate{Attempt: f.Attempt, WorkflowID: f.Target.WorkflowID, Scheduled: true, Start: f.Target.Start}
	wrong, end, manual, second := valid, valid, valid, valid
	wrong.WorkflowID += "other"
	end.Start = f.Target.End
	manual.Scheduled = false
	second.Attempt.RunAttemptID += "2"
	observe := func(records []Candidate, want ...a.Attempt) {
		t.Helper()
		f.Candidates(records)
		obs, err := f.CI.ObserveFullRun(ctx, f.Target)
		if err != nil || len(obs.Attempts) != len(want) {
			t.Fatalf("unexpected observation %+v %v", obs, err)
		}
		for _, x := range want {
			if !slices.Contains(obs.Attempts, x) {
				t.Fatal("lost candidate")
			}
		}
	}
	wrongHead := valid
	wrongHead.Attempt.HeadSHA = f.Decision.Change.BaseSHA
	observe([]Candidate{wrong, end, manual, wrongHead})
	observe([]Candidate{valid}, f.Attempt)
	observe([]Candidate{valid, second, valid}, f.Attempt, second.Attempt)
	inv := a.Inventory{Decision: f.Decision, TestIDs: []string{"001", "1"}}
	event := func(id, result string, attempt int) json.RawMessage {
		e, err := json.Marshal(map[string]any{"version": "test-events.v1", "repo": f.Attempt.Repo, "runner": f.Attempt.Runner, "head_sha": f.Attempt.HeadSHA, "run_id": f.Attempt.RunID, "run_attempt_id": f.Attempt.RunAttemptID, "test_id": id, "result": result, "test_attempt": attempt, "duration_ms": 1, "observed_at": "2026-11-01T00:00:00Z"})
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	failure, other, retry := event("001", "error", 1), event("1", "passed", 1), event("001", "passed", 2)
	for _, tc := range []struct {
		name                      string
		events                    []json.RawMessage
		delivery, proof, complete bool
		want                      int
	}{
		{"truncated", []json.RawMessage{failure}, false, true, false, 1},
		{"duplicate and later retry", []json.RawMessage{failure, failure, retry, other}, true, true, true, 3},
		{"conflicting retry", []json.RawMessage{failure, event("001", "passed", 1), other}, true, true, false, 2},
		{"skipped expected test", []json.RawMessage{failure, event("1", "skipped", 1)}, true, true, false, 2},
		{"missing expected test", []json.RawMessage{failure}, true, true, false, 1},
		{"unverified execution", []json.RawMessage{failure, other}, true, false, false, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f.Results(tc.events, tc.delivery, tc.proof)
			r, err := f.CI.ReadRunResults(ctx, f.Attempt, inv)
			if err != nil && tc.complete {
				t.Fatal(err)
			}
			if r.Complete != tc.complete || r.DeliveryComplete != tc.delivery || r.Attempt != f.Attempt || len(r.Events) != tc.want {
				t.Fatalf("unexpected results %+v", r)
			}
			found := false
			for _, raw := range r.Events {
				var e struct {
					ID     string `json:"test_id"`
					Result string `json:"result"`
				}
				if json.Unmarshal(raw, &e) != nil {
					t.Fatal("invalid event")
				}
				found = found || (e.ID == "001" && e.Result == "error")
			}
			if !found {
				t.Fatal("original observed error lost")
			}
		})
	}
	mismatch := f.Attempt
	mismatch.RunAttemptID += "wrong"
	r, _ := f.CI.ReadRunResults(ctx, mismatch, inv)
	if r.Complete || len(r.Events) != 0 {
		t.Fatal("wrong-attempt evidence")
	}
}

// Package resumefixture exercises a sequential, in-memory observation checkpoint.
package resumefixture

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/3rkes/ci-verification-layer/api/adapter"
	observer "github.com/3rkes/ci-verification-layer/services/safetynet/nightobserver"
)

// A checkpoint names one partial poll of one observer. It carries no results.
type checkpoint struct {
	target adapter.Target
	owner  *observer.Observer
	poll   int
}

type session struct {
	checkpoint
	last observer.Receipt
}

func (s *session) resume(token checkpoint, r observer.Reader) (observer.Receipt, error) {
	if token != s.checkpoint {
		return s.last, errors.New("checkpoint differs from current observation")
	}
	// Resume supplies no terminal evidence. Only the observer can judge completeness.
	receipt, err := s.owner.Poll(context.Background(), r)
	s.poll++
	s.last = receipt
	return receipt, err
}

type reader struct {
	t         *testing.T
	target    adapter.Target
	inventory adapter.Inventory
	results   adapter.Results
	polls     int
}

func (r *reader) ObserveFullRun(_ context.Context, target adapter.Target) (adapter.Observation, error) {
	r.t.Helper()
	if target != r.target {
		r.t.Fatal("changed observation target", target)
	}
	r.polls++
	return adapter.Observation{Attempts: []adapter.Attempt{r.results.Attempt}}, nil
}

func (r *reader) ReadRunResults(_ context.Context, a adapter.Attempt, inv adapter.Inventory) (adapter.Results, error) {
	r.t.Helper()
	if a != r.results.Attempt || !reflect.DeepEqual(inv, r.inventory) {
		r.t.Fatal("changed attempt or inventory")
	}
	return r.results, nil
}

const omitted = "civ_22222222222222222222222222222222"

func event(a adapter.Attempt, n int, result string) json.RawMessage {
	raw, err := json.Marshal(map[string]any{
		"version": "test-events.v1", "repo": a.Repo, "head_sha": a.HeadSHA, "runner": a.Runner,
		"run_id": a.RunID, "run_attempt_id": a.RunAttemptID, "test_id": omitted,
		"test_attempt": n, "result": result, "observed_at": "2026-12-01T00:10:00Z", "duration_ms": 10,
	})
	if err != nil {
		panic(err)
	}
	return raw
}

func TestResumePartialObservation(t *testing.T) {
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	target := adapter.Target{Repo: "org/repo", WorkflowID: "night.yml", HeadSHA: strings.Repeat("b", 40), Runner: "go", Start: start, End: start.Add(time.Hour)}
	inv := adapter.Inventory{Decision: adapter.Decision{
		Change: adapter.Change{Repo: target.Repo, PR: "8", HeadSHA: target.HeadSHA, BaseSHA: strings.Repeat("a", 40)},
		Runner: target.Runner, DecisionID: "d", InventoryID: "i",
	}, TestIDs: []string{omitted}}
	o, err := observer.New(target, inv, []string{})
	if err != nil {
		t.Fatal(err)
	}
	a := adapter.Attempt{Repo: target.Repo, HeadSHA: target.HeadSHA, Runner: target.Runner, RunID: "run", RunAttemptID: "one"}
	r := &reader{t: t, target: target, inventory: inv, results: adapter.Results{Attempt: a, Events: []json.RawMessage{event(a, 1, "failed")}}}
	first, err := o.Poll(context.Background(), r)
	want := []observer.Miss{{Attempt: a, TestID: omitted, TestAttempt: 1}}
	check := func(t *testing.T, got observer.Receipt, want []observer.Miss) {
		t.Helper()
		if got.FinalMisses != nil || !slices.Equal(got.ObservedMisses, want) || !slices.Equal(got.Candidates, []adapter.Attempt{a}) {
			t.Fatalf("unexpected partial receipt %+v, want misses %+v", got, want)
		}
	}
	if err != nil {
		t.Fatal(err)
	}
	check(t, first, want)
	token := checkpoint{target: target, owner: o, poll: 1}
	s := session{checkpoint: token, last: first}
	// The retry omits the initial failure and delivers a distinct error twice.
	r.results.Events = []json.RawMessage{event(a, 2, "error"), event(a, 2, "error")}
	r.results.DeliveryComplete, r.results.Complete = true, true
	got, err := s.resume(token, r)
	if err != nil || r.polls != 2 {
		t.Fatalf("resume: err=%v polls=%d", err, r.polls)
	}
	want = append(want, observer.Miss{Attempt: a, TestID: omitted, TestAttempt: 2})
	check(t, got, want)
	for name, mutate := range map[string]func(*checkpoint){
		"stale": func(c *checkpoint) { c.poll = token.poll },
		"repository": func(c *checkpoint) { c.target.Repo += "-other" },
		"workflow": func(c *checkpoint) { c.target.WorkflowID += "-other" },
		"head": func(c *checkpoint) { c.target.HeadSHA = strings.Repeat("c", 40) },
		"runner": func(c *checkpoint) { c.target.Runner = "pytest" },
		"start": func(c *checkpoint) { c.target.Start = start.Add(time.Minute) },
		"end": func(c *checkpoint) { c.target.End = target.End.Add(time.Minute) },
		"observer": func(c *checkpoint) { c.owner = nil },
	} {
		t.Run(name, func(t *testing.T) {
			bad := s.checkpoint
			mutate(&bad)
			prior := s.checkpoint
			got, err := s.resume(bad, r)
			if err == nil || r.polls != 2 || prior != s.checkpoint {
				t.Fatal("invalid checkpoint accepted or consumed")
			}
			check(t, got, want)
		})
	}
	// Replay all occurrences with optimistic delivery flags. A token still
	// cannot substitute for independent terminal evidence.
	r.results.Events = append(r.results.Events, event(a, 1, "failed"))
	got, err = s.resume(s.checkpoint, r)
	if err != nil || r.polls != 3 {
		t.Fatalf("retry: err=%v polls=%d", err, r.polls)
	}
	check(t, got, want)
}

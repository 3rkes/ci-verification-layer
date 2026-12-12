// Package adaptertest exercises the public CI interface against synthetic provider data.
package adaptertest

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	a "github.com/3rkes/ci-verification-layer/api/adapter"
)

// Fixture is supplied by an adapter test using its fake provider transport.
// Checks counts persisted checks for the fixture decision; Writes counts all
// provider mutations. SeedResults replaces the full-run plugin event stream.
type Fixture struct {
	CI             a.CI
	Decision       a.Decision
	Target         a.Target
	Attempt        a.Attempt
	Checks, Writes func() int
	SeedResults    func(events []json.RawMessage)
}

// Run expects one matching scheduled full run in Target, a complete immutable
// inventory containing only "001", and a verified rename from "old" to "new".
func Run(t *testing.T, f Fixture) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	d, err := f.CI.ReadDiff(ctx, f.Decision.Change)
	if !d.Usable(ctx, f.Decision.Change, err) || len(d.Files) != 1 || d.Files[0] != (a.File{Status: "renamed", OldPath: "old", Path: "new"}) {
		t.Fatalf("unexpected rename comparison: %+v, %v", d, err)
	}
	stale := f.Decision.Change
	stale.HeadSHA = stale.BaseSHA
	mismatched, err := f.CI.ReadDiff(ctx, stale)
	if mismatched.Usable(ctx, stale, err) {
		t.Fatal("accepted stale comparison")
	}
	expired, stop := context.WithDeadline(ctx, time.Now().Add(-time.Second))
	defer stop()
	late, err := f.CI.ReadDiff(expired, f.Decision.Change)
	if late.Usable(expired, f.Decision.Change, err) {
		t.Fatal("late result eligible for selection")
	}
	summary := a.Summary{Decision: f.Decision, Inventory: 1, Selected: 1}
	for range 2 {
		if err := f.CI.ReportCheckSummary(ctx, summary); err != nil {
			t.Fatal(err)
		}
	}
	if f.Checks() != 1 {
		t.Fatal("replayed summary must converge on one check")
	}
	writes := f.Writes()
	for range 2 {
		obs, err := f.CI.ObserveFullRun(ctx, f.Target)
		if err != nil || obs.Attempt == nil || *obs.Attempt != f.Attempt {
			t.Fatalf("unexpected observation: %+v, %v", obs, err)
		}
	}
	other := f.Target
	other.HeadSHA = stale.HeadSHA
	missing, err := f.CI.ObserveFullRun(ctx, other)
	if err != nil || missing.Attempt != nil || f.Writes() != writes {
		t.Fatal("nightly lookup must only observe matching attempts")
	}
	inventory := a.Inventory{Decision: f.Decision, TestIDs: []string{"001"}}
	f.SeedResults(nil)
	partial, err := f.CI.ReadRunResults(ctx, f.Attempt, inventory)
	if err == nil && partial.Complete {
		t.Fatal("missing events reported complete")
	}
	event, err := json.Marshal(map[string]any{"version": "test-events.v1", "repo": f.Attempt.Repo, "head_sha": f.Attempt.HeadSHA, "runner": f.Attempt.Runner, "run_id": f.Attempt.RunID, "run_attempt_id": f.Attempt.RunAttemptID, "test_id": "001", "test_attempt": 1, "result": "failed", "duration_ms": 1, "observed_at": "2026-11-01T00:00:00Z"})
	if err != nil {
		t.Fatal(err)
	}
	f.SeedResults([]json.RawMessage{event})
	complete, err := f.CI.ReadRunResults(ctx, f.Attempt, inventory)
	if err != nil || !complete.Complete || complete.Attempt != f.Attempt || len(complete.Events) != 1 {
		t.Fatalf("missing complete evidence: %+v, %v", complete, err)
	}
	var got struct {
		ID     string `json:"test_id"`
		Result string `json:"result"`
	}
	if json.Unmarshal(complete.Events[0], &got) != nil || got.ID != "001" || got.Result != "failed" {
		t.Fatal("opaque ID or observed failure lost")
	}
}

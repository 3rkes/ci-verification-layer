package adaptertest

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	a "github.com/3rkes/ci-verification-layer/api/adapter"
)

// synthetic contains only the records in Run's fixture. Provider adapters
// invoke the same suite with a fake transport behind their normal entry point.
type synthetic struct {
	Fixture
	checks map[a.Decision]a.Summary
	events []json.RawMessage
	writes int
}

func (s *synthetic) ReadDiff(ctx context.Context, c a.Change) (a.Diff, error) {
	return a.Diff{Change: s.Decision.Change, Complete: c == s.Decision.Change, Files: []a.File{{Status: "renamed", OldPath: "old", Path: "new"}}}, ctx.Err()
}
func (s *synthetic) ReportCheckSummary(ctx context.Context, v a.Summary) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.checks[v.Decision] = v
	s.writes++
	return nil
}
func (s *synthetic) ObserveFullRun(ctx context.Context, v a.Target) (a.Observation, error) {
	if v == s.Target {
		return a.Observation{Attempt: &s.Attempt}, ctx.Err()
	}
	return a.Observation{}, ctx.Err()
}
func (s *synthetic) ReadRunResults(ctx context.Context, v a.Attempt, i a.Inventory) (a.Results, error) {
	found := map[string]bool{}
	for _, event := range s.events {
		var e struct {
			ID string `json:"test_id"`
		}
		if err := json.Unmarshal(event, &e); err != nil {
			return a.Results{}, err
		}
		found[e.ID] = true
	}
	complete := v == s.Attempt && i.Decision == s.Decision && len(found) == len(i.TestIDs)
	for _, id := range i.TestIDs {
		complete = complete && found[id]
	}
	return a.Results{Attempt: v, Complete: complete, Events: s.events}, ctx.Err()
}

func TestContractFixture(t *testing.T) {
	change := a.Change{Repo: "example/widgets", PR: "1", BaseSHA: strings.Repeat("a", 40), HeadSHA: strings.Repeat("b", 40)}
	start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	s := synthetic{checks: map[a.Decision]a.Summary{}}
	s.Fixture = Fixture{CI: &s, Decision: a.Decision{Change: change, Runner: "go", InventoryID: "inventory", DecisionID: "decision"},
		Target:  a.Target{Repo: change.Repo, HeadSHA: change.HeadSHA, Runner: "go", Start: start, End: start.Add(time.Hour)},
		Attempt: a.Attempt{Repo: change.Repo, HeadSHA: change.HeadSHA, Runner: "go", RunID: "01", RunAttemptID: "001"},
		Checks:  func() int { return len(s.checks) }, Writes: func() int { return s.writes }, SeedResults: func(events []json.RawMessage) { s.events = events }}
	Run(t, s.Fixture)
}

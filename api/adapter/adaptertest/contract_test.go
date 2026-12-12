package adaptertest

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	a "github.com/3rkes/ci-verification-layer/api/adapter"
	"maps"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// synthetic models only the provider records needed to exercise the suite.
// The integration adapter supplies its own transport fixture to the same Run.
type synthetic struct {
	Fixture
	pages          []Page
	afterPage      func(context.Context)
	candidates     []Candidate
	events         []json.RawMessage
	delivery, full bool
	mu             sync.Mutex
	checks         []Check
	writes         int
	loseResponse   bool
}

func (s *synthetic) ReadDiff(ctx context.Context, c a.Change) (a.Diff, error) {
	files := []a.File{}
	for _, p := range s.pages {
		if ctx.Err() != nil {
			return a.Diff{}, ctx.Err()
		}
		s.afterPage(ctx)
		if ctx.Err() != nil {
			return a.Diff{}, ctx.Err()
		}
		if p.Change != c || p.Truncated {
			return a.Diff{}, errors.New("unverified page")
		}
		for _, file := range p.Files {
			if file.Path == "" || file.Status == "renamed" && file.OldPath == "" {
				return a.Diff{}, errors.New("missing path")
			}
			files = append(files, file)
		}
		if !p.More {
			return a.Diff{Change: c, Complete: true, Files: files}, nil
		}
	}
	return a.Diff{}, errors.New("missing next page")
}

func (s *synthetic) ReportCheckSummary(ctx context.Context, v a.Summary) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, row := range s.checks {
		d := row.Summary.Decision
		if row.App != s.App || d.Change.Repo != v.Decision.Change.Repo || d.DecisionID != v.Decision.DecisionID {
			continue
		}
		if d != v.Decision {
			return errors.New("decision binding conflict")
		}
		if row.Summary.ComparisonComplete && !v.ComparisonComplete || row.Summary.ObservedMisses > v.ObservedMisses {
			return nil
		}
		s.checks[i].Summary = v
		s.writes++
		return nil
	}
	s.checks = append(s.checks, Check{s.App, v})
	s.writes++
	if s.loseResponse {
		s.loseResponse = false
		return errors.New("response lost")
	}
	return nil
}
func (s *synthetic) ObserveFullRun(ctx context.Context, t a.Target) (a.Observation, error) {
	var out a.Observation
	for _, c := range s.candidates {
		v := c.Attempt
		if c.WorkflowID == t.WorkflowID && c.Scheduled && v.Repo == t.Repo && v.Runner == t.Runner && v.HeadSHA == t.HeadSHA && !c.Start.Before(t.Start) && c.Start.Before(t.End) && !slices.Contains(out.Attempts, v) {
			out.Attempts = append(out.Attempts, v)
		}
	}
	return out, ctx.Err()
}
func (s *synthetic) ReadRunResults(ctx context.Context, v a.Attempt, inv a.Inventory) (a.Results, error) {
	r := a.Results{Attempt: v}
	if v != s.Attempt || inv.Decision != s.Decision {
		return r, errors.New("unbound attempt")
	}
	r.DeliveryComplete = s.delivery
	complete := s.delivery && s.full
	type key struct {
		ID     string `json:"test_id"`
		Number int    `json:"test_attempt"`
	}
	seen := map[key]json.RawMessage{}
	executed := map[string]bool{}
	for _, raw := range s.events {
		var k key
		var e struct {
			Result string `json:"result"`
		}
		if json.Unmarshal(raw, &k) != nil || json.Unmarshal(raw, &e) != nil {
			return r, errors.New("invalid record")
		}
		if old, ok := seen[k]; ok {
			if !bytes.Equal(old, raw) {
				complete = false
			}
			continue
		}
		seen[k] = raw
		r.Events = append(r.Events, raw)
		if !slices.Contains(inv.TestIDs, k.ID) {
			complete = false
		}
		if e.Result != "skipped" {
			executed[k.ID] = true
		}
	}
	expected := map[string]bool{}
	for _, id := range inv.TestIDs {
		expected[id] = true
	}
	r.Complete = complete && maps.Equal(expected, executed)
	return r, ctx.Err()
}
func TestContractFixture(t *testing.T) {
	change := a.Change{Repo: "example/widgets", PR: "1", BaseSHA: strings.Repeat("a", 40), HeadSHA: strings.Repeat("b", 40)}
	start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	s := synthetic{}
	s.Fixture = Fixture{CI: &s, Decision: a.Decision{Change: change, Runner: "go", InventoryID: "inventory", DecisionID: "decision"}, App: "app-under-test",
		Target:     a.Target{Repo: change.Repo, HeadSHA: change.HeadSHA, Runner: "go", WorkflowID: "scheduled-suite", Start: start, End: start.Add(time.Hour)},
		Attempt:    a.Attempt{Repo: change.Repo, HeadSHA: change.HeadSHA, Runner: "go", RunID: "01", RunAttemptID: "001"},
		Pages:      func(p []Page, h func(context.Context)) { s.pages = p; s.afterPage = h },
		Candidates: func(c []Candidate) { s.candidates = c }, Results: func(e []json.RawMessage, d, f bool) { s.events = e; s.delivery = d; s.full = f },
		SeedCheck: func(c Check) { s.checks = append(s.checks, c) }, Checks: func() []Check { return slices.Clone(s.checks) }, LoseNextWriteResponse: func() { s.loseResponse = true }, Writes: func() int { return s.writes }}
	Run(t, s.Fixture)
}

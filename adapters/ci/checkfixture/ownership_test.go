package checkfixture

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/3rkes/ci-verification-layer/api/adapter"
)

const name = "Shadow advisory"

type check struct {
	owner, name, conclusion string
	summary                 adapter.Summary
}

type fakeProvider struct {
	mu                 sync.Mutex
	authenticatedOwner string
	checks             []check
	writes             int
}

// The lock models an atomic identity lookup and write in the fake store.
func (p *fakeProvider) ReportCheckSummary(ctx context.Context, s adapter.Summary) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if p.authenticatedOwner == "" {
		return errors.New("unknown authenticated owner")
	}
	index := -1
	for i, c := range p.checks {
		prior := c.summary.Decision
		if prior.Change.Repo != s.Decision.Change.Repo || prior.DecisionID != s.Decision.DecisionID {
			continue
		}
		if c.owner == "" {
			return errors.New("unknown check owner")
		}
		if c.owner != p.authenticatedOwner {
			continue
		}
		if prior != s.Decision || index != -1 {
			return errors.New("conflicting decision binding")
		}
		index = i
	}
	if index >= 0 {
		prior := p.checks[index].summary
		if prior.ComparisonComplete && !s.ComparisonComplete {
			s.Selected, s.Inventory = prior.Selected, prior.Inventory
		}
		s.ComparisonComplete = s.ComparisonComplete || prior.ComparisonComplete
		s.ObservedMisses = max(s.ObservedMisses, prior.ObservedMisses)
	}
	next := check{owner: p.authenticatedOwner, name: name, conclusion: "neutral", summary: s}
	if index < 0 {
		p.checks = append(p.checks, next)
	} else {
		if p.checks[index] == next {
			return nil
		}
		p.checks[index] = next
	}
	p.writes++
	return nil
}

func advisory() adapter.Summary {
	return adapter.Summary{Decision: adapter.Decision{Change: adapter.Change{Repo: "fixture/repo", PR: "pr-1", BaseSHA: "base-a", HeadSHA: "head-b"}, Runner: "fixture-runner", InventoryID: "inventory-1", DecisionID: "decision-1"}, Selected: 1, Inventory: 2}
}

func TestForeignAndConcurrentFirstDelivery(t *testing.T) {
	s := advisory()
	foreign := check{"other-app", name, "success", s}
	p := fakeProvider{authenticatedOwner: "fixture-app", checks: []check{foreign}}
	start := make(chan struct{})
	results := make(chan error, 2)
	for range 2 {
		go func() { <-start; results <- p.ReportCheckSummary(context.Background(), s) }()
	}
	close(start)
	for range 2 {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	if err := p.ReportCheckSummary(context.Background(), s); err != nil {
		t.Fatal(err)
	}
	want := check{"fixture-app", name, "neutral", s}
	if p.writes != 1 || len(p.checks) != 2 || p.checks[0] != foreign || p.checks[1] != want {
		t.Fatalf("writes=%d checks=%+v", p.writes, p.checks)
	}
}

func TestUnknownOwnerStopsWrites(t *testing.T) {
	for _, owners := range [][2]string{{"", "fixture-app"}, {"fixture-app", ""}} {
		s := advisory()
		before := check{owners[1], name, "success", s}
		p := fakeProvider{authenticatedOwner: owners[0], checks: []check{before}}
		if err := p.ReportCheckSummary(context.Background(), s); err == nil || p.writes != 0 || len(p.checks) != 1 || p.checks[0] != before {
			t.Fatalf("owners=%q writes=%d checks=%+v", owners, p.writes, p.checks)
		}
	}
}

func TestStaleEvidenceAndConflictingHead(t *testing.T) {
	p := fakeProvider{authenticatedOwner: "fixture-app"}
	partial := advisory()
	complete := partial
	complete.ComparisonComplete, complete.ObservedMisses = true, 1
	for _, s := range []adapter.Summary{partial, complete, partial} {
		if err := p.ReportCheckSummary(context.Background(), s); err != nil {
			t.Fatal(err)
		}
	}
	conflict := complete
	conflict.Decision.Change.HeadSHA = "other-head"
	if err := p.ReportCheckSummary(context.Background(), conflict); err == nil {
		t.Fatal("accepted conflicting head")
	}
	if len(p.checks) != 1 || p.checks[0].summary != complete || p.writes != 2 {
		t.Fatalf("writes=%d checks=%+v", p.writes, p.checks)
	}
}

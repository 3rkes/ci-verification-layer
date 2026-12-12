// Package service composes the selection.v1 handler without opening a listener.
package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"slices"

	"github.com/3rkes/ci-verification-layer/services/selection"
	"github.com/3rkes/ci-verification-layer/services/selection/coverageinput"
	"github.com/3rkes/ci-verification-layer/services/selection/httpapi"
	"github.com/3rkes/ci-verification-layer/services/selection/reasonevidence"
)

// Snapshot binds the complete resolved import graph and normalized full-run
// evidence to the applicable request. Coverage must describe the request head.
type Snapshot struct {
	httpapi.Binding
	Coverage        coverageinput.Evidence
	Imports         map[string][]string
	ImportsComplete bool
}

// Safety is an affirmative assessment of this exact diff. Required is the
// complete union of always-run and recently failed IDs, including an explicit
// empty slice when neither applies.
type Safety struct {
	httpapi.Binding
	Changes  []httpapi.Change
	Allow    bool
	Required []string
}

type Policy struct {
	httpapi.Binding
	Confidence, Cutoff *float64
}

// Providers supply immutable evidence and honor the request deadline.
type Dependencies struct {
	Snapshot func(context.Context, httpapi.Binding) (Snapshot, error)
	Safety   func(context.Context, httpapi.Request) (Safety, error)
	Policy   func(context.Context, httpapi.Binding) (Policy, error)
	Reasons  interface {
		Save(reasonevidence.DecisionID, []reasonevidence.TestID, map[reasonevidence.TestID]reasonevidence.Reason) error
	}
}

func NewHandler(deps Dependencies) http.Handler {
	return httpapi.NewHandler(deps.decide)
}

func validScore(v *float64) bool { return v != nil && *v >= 0 && *v <= 1 }

func (s Snapshot) input(r httpapi.Request) (selection.Input, bool) {
	e := s.Coverage
	if s.Binding != r.Binding || !s.ImportsComplete || s.Imports == nil || !e.Usable || len(e.Reasons) != 0 ||
		e.Repo != r.Repo || e.Head != r.HeadSHA || e.Runner != r.Runner || e.InventoryID != r.InventoryID ||
		e.Run == "" || e.Attempt == "" || len(e.Tests) != len(r.Inventory) {
		return selection.Input{}, false
	}
	in := selection.Input{Tests: r.Inventory, Coverage: map[string][]string{}, Imports: s.Imports}
	pending := make(map[string]bool, len(r.Inventory))
	for _, id := range r.Inventory {
		pending[id] = true
	}
	for _, test := range e.Tests {
		if !pending[test.ID] || test.Coverage == nil {
			return selection.Input{}, false
		}
		delete(pending, test.ID)
		for _, path := range test.Coverage {
			in.Coverage[path] = append(in.Coverage[path], test.ID)
		}
	}
	for _, c := range r.ChangedFiles {
		in.ChangedFiles = append(in.ChangedFiles, c.Path)
		if c.OldPath != "" {
			in.ChangedFiles = append(in.ChangedFiles, c.OldPath)
		}
	}
	return in, true
}

func (deps Dependencies) decide(ctx context.Context, r httpapi.Request) (httpapi.Decision, *float64, error) {
	var token [16]byte
	if _, err := rand.Read(token[:]); err != nil {
		return httpapi.Decision{}, nil, err
	}
	full := httpapi.Decision{Binding: r.Binding, DecisionID: hex.EncodeToString(token[:]), Kind: "response",
		FullSuite: true, FallbackReason: "missing_evidence", Selected: []httpapi.Selection{}, Skipped: []httpapi.Skip{}}
	if deps.Snapshot == nil || deps.Policy == nil || deps.Safety == nil || deps.Reasons == nil || len(r.Inventory) == 0 || len(r.ChangedFiles) == 0 {
		return full, nil, nil
	}
	query := r
	query.ChangedFiles = slices.Clone(r.ChangedFiles)
	query.Inventory = slices.Clone(r.Inventory)
	safe, err := deps.Safety(ctx, query)
	if err != nil || ctx.Err() != nil {
		return full, nil, err
	}
	if safe.Binding != r.Binding || !slices.Equal(safe.Changes, r.ChangedFiles) || safe.Required == nil {
		return full, nil, nil
	}
	if !safe.Allow {
		full.FallbackReason = "unsafe_change"
		return full, nil, nil
	}
	p, err := deps.Policy(ctx, r.Binding)
	if err != nil || ctx.Err() != nil {
		return full, nil, err
	}
	if p.Binding != r.Binding || !validScore(p.Confidence) || !validScore(p.Cutoff) {
		return full, nil, nil
	}
	if *p.Confidence < *p.Cutoff {
		full.FallbackReason = "low_confidence"
		return full, nil, nil
	}
	s, err := deps.Snapshot(ctx, r.Binding)
	if err != nil || ctx.Err() != nil {
		return full, nil, err
	}
	in, ok := s.input(r)
	if !ok {
		return full, nil, nil
	}
	result, err := selection.Select(in)
	if err != nil || result.FullSuite {
		return full, nil, err
	}
	selected := map[string]bool{}
	for _, id := range result.SelectedTests {
		selected[id] = true
	}
	for _, id := range safe.Required {
		selected[id] = true
	}
	d := full
	d.FullSuite, d.FallbackReason, d.Confidence = false, "", p.Confidence
	kind := map[string]string{"pytest": "pytest_nodeid", "go": "go_test", "vitest": "vitest_test", "jest": "jest_test"}[r.Runner]
	for _, id := range r.Inventory {
		if selected[id] {
			d.Selected = append(d.Selected, httpapi.Selection{Kind: kind, TestID: id})
			delete(selected, id)
		}
	}
	if len(selected) != 0 || len(d.Selected) == 0 {
		return full, nil, nil
	}
	omitted := []reasonevidence.TestID{}
	reasons := map[reasonevidence.TestID]reasonevidence.Reason{}
	for _, skip := range result.SkippedTests {
		// Required IDs can override a coverage skip.
		if slices.Contains(safe.Required, skip.TestID) {
			continue
		}
		if skip.Reason != selection.SkipOutsideChange {
			return full, nil, nil
		}
		id := reasonevidence.TestID(skip.TestID)
		omitted = append(omitted, id)
		reasons[id] = reasonevidence.Reason{Rule: reasonevidence.OutsideGraph}
		d.Skipped = append(d.Skipped, httpapi.Skip{TestID: skip.TestID, Reason: httpapi.Reason{Rule: reasonevidence.OutsideGraph}})
	}
	if ctx.Err() != nil {
		return full, nil, ctx.Err()
	}
	if err := deps.Reasons.Save(reasonevidence.DecisionID(d.DecisionID), omitted, reasons); err != nil {
		return full, nil, err
	}
	return d, p.Cutoff, nil
}

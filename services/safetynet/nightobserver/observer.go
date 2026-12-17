// Package nightobserver reconciles one immutable nightly target in memory.
package nightobserver

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"

	"github.com/3rkes/ci-verification-layer/api/adapter"
)

type Reader interface {
	ObserveFullRun(context.Context, adapter.Target) (adapter.Observation, error)
	ReadRunResults(context.Context, adapter.Attempt, adapter.Inventory) (adapter.Results, error)
}

type Miss struct {
	Attempt     adapter.Attempt
	TestID      string
	TestAttempt uint64
}

type Receipt struct {
	Candidates     []adapter.Attempt
	ObservedMisses []Miss
	// FinalMisses is nil while evidence is outstanding.
	FinalMisses *int
}

type event struct {
	Version  string
	Repo     string
	Head     string `json:"head_sha"`
	Runner   string
	Run      string `json:"run_id"`
	Attempt  string `json:"run_attempt_id"`
	Test     string `json:"test_id"`
	Number   uint64 `json:"test_attempt"`
	Result   string
	Observed string `json:"observed_at"`
	Duration int64  `json:"duration_ms"`
	Coverage []string
}

// Observer is owned by one caller. Poll sequentially for the same window.
type Observer struct {
	target     adapter.Target
	inventory  adapter.Inventory
	selected   map[string]bool
	candidates []adapter.Attempt
	misses     []Miss
	events     map[Miss]event
	conflict   bool
}

func New(target adapter.Target, inventory adapter.Inventory, selected []string) (*Observer, error) {
	d := inventory.Decision
	if target.Repo == "" || target.HeadSHA == "" || target.WorkflowID == "" || target.Runner == "" || target.Start.IsZero() || !target.Start.Before(target.End) || target.Repo != d.Change.Repo || target.HeadSHA != d.Change.HeadSHA || target.Runner != d.Runner || d.Change.PR == "" || d.Change.BaseSHA == "" || d.DecisionID == "" || d.InventoryID == "" || len(inventory.TestIDs) == 0 || selected == nil {
		return nil, errors.New("unbound target, inventory or selection")
	}
	target.Start = target.Start.UTC()
	target.End = target.End.UTC()
	membership := make(map[string]bool, len(inventory.TestIDs))
	for _, id := range inventory.TestIDs {
		if _, dup := membership[id]; dup || strings.TrimSpace(id) == "" {
			return nil, errors.New("invalid inventory")
		}
		membership[id] = false
	}
	for _, id := range selected {
		v, ok := membership[id]
		if !ok || v {
			return nil, errors.New("invalid selection")
		}
		membership[id] = true
	}
	inventory.TestIDs = slices.Clone(inventory.TestIDs)
	return &Observer{target: target, inventory: inventory, selected: membership, events: make(map[Miss]event)}, nil
}

// Occurrence identifies a test execution within one fixed run attempt.
type Occurrence struct {
	TestID      string
	TestAttempt uint64
}

// Terminal is independent full-suite completion evidence supplied by the fixture.
// Occurrences come from the completion record, never from the delivered events.
type Terminal struct {
	Target      adapter.Target
	Decision    adapter.Decision
	Attempt     adapter.Attempt
	Occurrences []Occurrence
}

func (o *Observer) terminalMatches(records []Terminal, a adapter.Attempt, seen map[Miss]bool) bool {
	var matched bool
	for _, record := range records {
		record.Target.Start = record.Target.Start.UTC()
		record.Target.End = record.Target.End.UTC()
		if record.Target != o.target || record.Decision != o.inventory.Decision || record.Attempt != a {
			continue
		}
		if len(record.Occurrences) != len(seen) {
			return false
		}
		inventory := make(map[Miss]bool, len(record.Occurrences))
		for _, occ := range record.Occurrences {
			key := Miss{a, occ.TestID, occ.TestAttempt}
			if inventory[key] || !seen[key] {
				return false
			}
			inventory[key] = true
		}
		matched = true
	}
	return matched
}

func (o *Observer) Poll(ctx context.Context, r Reader, terminals ...Terminal) (Receipt, error) {
	obs, err := r.ObserveFullRun(ctx, o.target)
	complete := err == nil && len(obs.Attempts) > 0
	var current []adapter.Attempt
	for _, a := range obs.Attempts {
		if a.Repo != o.target.Repo || a.HeadSHA != o.target.HeadSHA || a.Runner != o.target.Runner || a.RunID == "" || a.RunAttemptID == "" {
			complete = false
			continue
		}
		if !slices.Contains(o.candidates, a) {
			o.candidates = append(o.candidates, a)
		}
		if !slices.Contains(current, a) {
			current = append(current, a)
		}
	}
	for _, a := range current {
		if ctx.Err() != nil {
			break
		}
		inv := o.inventory
		inv.TestIDs = slices.Clone(inv.TestIDs)
		results, readErr := r.ReadRunResults(ctx, a, inv)
		err = errors.Join(err, readErr)
		if results.Attempt != a {
			complete = false
			continue
		}
		executed := make(map[string]bool)
		seen := make(map[Miss]bool)
		for _, raw := range results.Events {
			var e event
			if json.Unmarshal(raw, &e) != nil || e.Version != "test-events.v1" || e.Repo != a.Repo || e.Head != a.HeadSHA || e.Runner != a.Runner || e.Run != a.RunID || e.Attempt != a.RunAttemptID || e.Number == 0 {
				complete = false
				continue
			}
			picked, ok := o.selected[e.Test]
			if !ok || !slices.Contains([]string{"failed", "error", "passed", "skipped"}, e.Result) {
				complete = false
				continue
			}
			k := Miss{a, e.Test, e.Number}
			seen[k] = true
			if prior, exists := o.events[k]; exists {
				if !reflect.DeepEqual(prior, e) {
					o.conflict = true
				}
			} else {
				o.events[k] = e
			}
			if !picked && (e.Result == "failed" || e.Result == "error") && !slices.Contains(o.misses, k) {
				o.misses = append(o.misses, k)
			}
			if e.Result != "skipped" {
				executed[e.Test] = true
			}
		}
		for k := range o.events {
			if k.Attempt == a && !seen[k] {
				complete = false
			}
		}
		complete = complete && results.DeliveryComplete && results.Complete && len(executed) == len(o.selected) && o.terminalMatches(terminals, a, seen)
	}
	receipt := Receipt{Candidates: slices.Clone(o.candidates), ObservedMisses: slices.Clone(o.misses)}
	err = errors.Join(err, ctx.Err())
	if complete && err == nil && !o.conflict && len(o.candidates) == 1 {
		n := len(o.misses)
		receipt.FinalMisses = &n
	}
	return receipt, err
}

// Package advisory builds offline, provider-neutral shadow summaries.
package advisory

import (
	"errors"
	"regexp"
	"strings"

	"github.com/3rkes/ci-verification-layer/api/adapter"
	"github.com/3rkes/ci-verification-layer/services/shadow"
)

var headID = regexp.MustCompile("^([0-9a-f]{40}|[0-9a-f]{64})$")

// Comparison is stored, joined evidence for one decision. Misses contains
// one row per omitted failed execution, including failed retries. Delivery
// deduplication and verification of full-suite coverage precede this boundary.
type Comparison struct {
	Decision adapter.Decision
	Complete bool
	Misses   []shadow.Miss
}

// Build takes inventory counts from the requested decision. ObservedMisses
// is a lower bound until ComparisonComplete is true. A nil miss collection
// means unknown even if evidence is marked complete.
func Build(decision adapter.Decision, selected, inventory uint64, evidence *Comparison) (adapter.Summary, error) {
	change := decision.Change
	if !headID.MatchString(change.HeadSHA) ||
		strings.TrimSpace(change.Repo) == "" || strings.TrimSpace(change.PR) == "" ||
		strings.TrimSpace(change.BaseSHA) == "" || strings.TrimSpace(decision.Runner) == "" ||
		strings.TrimSpace(decision.InventoryID) == "" || strings.TrimSpace(decision.DecisionID) == "" {
		return adapter.Summary{}, errors.New("advisory requires a bound decision and full lowercase head SHA")
	}
	if selected > inventory {
		return adapter.Summary{}, errors.New("selected count exceeds inventory")
	}
	summary := adapter.Summary{Decision: decision, Selected: selected, Inventory: inventory}
	if evidence != nil && evidence.Decision == decision {
		if misses := shadow.BreakDownMisses(evidence.Misses); misses != nil {
			// Retries add failed executions but consume only one inventory slot per ID.
			summary.ObservedMisses = uint64(misses.Total)
			summary.ComparisonComplete = evidence.Complete && uint64(len(misses.ByID)) <= inventory-selected
		}
	}
	return summary, nil
}

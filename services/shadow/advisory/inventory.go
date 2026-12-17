package advisory

import (
	"errors"
	"strings"

	"github.com/3rkes/ci-verification-layer/api/adapter"
)

// BuildForInventory builds an advisory for an explicit selection. A missed
// execution outside the omitted set still counts, but prevents completeness.
func BuildForInventory(inventory adapter.Inventory, selected []string, evidence *Comparison) (adapter.Summary, error) {
	if len(inventory.TestIDs) == 0 || selected == nil {
		return adapter.Summary{}, errors.New("advisory requires a populated inventory and a selection")
	}

	omitted := make(map[string]bool, len(inventory.TestIDs))
	for _, id := range inventory.TestIDs {
		if strings.TrimSpace(id) == "" || omitted[id] {
			return adapter.Summary{}, errors.New("inventory requires unique nonblank test IDs")
		}
		omitted[id] = true
	}
	for _, id := range selected {
		// Removing each ID also rejects repeated selections.
		if !omitted[id] {
			return adapter.Summary{}, errors.New("selection requires unique IDs from the inventory")
		}
		delete(omitted, id)
	}

	summary, err := Build(inventory.Decision, uint64(len(selected)), uint64(len(inventory.TestIDs)), evidence)
	// Only matching, known evidence can be complete after Build.
	if err != nil || !summary.ComparisonComplete {
		return summary, err
	}
	for _, miss := range evidence.Misses {
		if !omitted[miss.TestID] {
			summary.ComparisonComplete = false
			break
		}
	}
	return summary, nil
}

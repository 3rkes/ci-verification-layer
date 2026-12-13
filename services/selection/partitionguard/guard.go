// Package partitionguard prepares an offline partition for serialization.
package partitionguard

import (
	"slices"

	"github.com/3rkes/ci-verification-layer/services/selection/partition"
)

// Result contains only the full-suite directive when validation fails.
type Result struct {
	FullSuite bool               `json:"full_suite"`
	Selected  []partition.TestID `json:"selected,omitempty"`
	Skipped   []partition.Skip   `json:"skipped,omitempty"`
}

// Prepare returns a validated snapshot independent of subsequent input changes.
func Prepare(inventory, selected []partition.TestID, skipped []partition.Skip) Result {
	if partition.Validate(inventory, selected, skipped) != nil {
		return Result{FullSuite: true}
	}
	skips := slices.Clone(skipped)
	for i, skip := range skips {
		if skip.Reason.Score != nil {
			score := *skip.Reason.Score
			skips[i].Reason.Score = &score
		}
	}
	return Result{Selected: slices.Clone(selected), Skipped: skips}
}

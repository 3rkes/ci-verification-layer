// Package partition checks proposed test partitions against an independent inventory.
package partition

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/3rkes/ci-verification-layer/services/selection/reasonevidence"
)

type TestID = reasonevidence.TestID
type Reason = reasonevidence.Reason

// Skip pairs one exact inventory ID with its proposed selection.v1 evidence.
type Skip struct {
	ID     TestID
	Reason Reason
}

// Validate returns nil only for a complete disjoint partition with at least one
// selected test. Any error requires a full suite. Inputs are read-only.
func Validate(inventory, selected []TestID, skipped []Skip) error {
	if len(selected) == 0 || len(selected) > len(inventory) || len(skipped) != len(inventory)-len(selected) {
		return fmt.Errorf("%w: empty selection or partition size mismatch", reasonevidence.ErrFullSuite)
	}
	remaining := make(map[TestID]struct{}, len(inventory))
	for _, id := range inventory {
		s := string(id)
		if !utf8.ValidString(s) || utf8.RuneCountInString(s) > 1024 || strings.TrimSpace(s) == "" ||
			strings.IndexFunc(s, func(r rune) bool { return r < 32 || r == 127 }) >= 0 {
			return fmt.Errorf("%w: invalid inventory ID", reasonevidence.ErrFullSuite)
		}
		if _, exists := remaining[id]; exists {
			return fmt.Errorf("%w: duplicate inventory ID", reasonevidence.ErrFullSuite)
		}
		remaining[id] = struct{}{}
	}
	consume := func(id TestID) error {
		if _, ok := remaining[id]; !ok {
			return fmt.Errorf("%w: unknown or repeated partition ID", reasonevidence.ErrFullSuite)
		}
		delete(remaining, id)
		return nil
	}
	for _, id := range selected {
		if err := consume(id); err != nil {
			return err
		}
	}
	for _, skip := range skipped {
		if err := consume(skip.ID); err != nil {
			return err
		}
		if !validReason(skip.Reason) {
			return fmt.Errorf("%w: invalid skip reason", reasonevidence.ErrFullSuite)
		}
	}
	return nil
}

func validReason(reason Reason) bool {
	switch reason.Rule {
	case reasonevidence.OutsideGraph:
		return reason.Score == nil
	case reasonevidence.ModelScore:
		return reason.Score != nil && *reason.Score >= 0 && *reason.Score <= 1
	default:
		return false
	}
}

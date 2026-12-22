// Package reasonreadfixture models offline reads of synthetic skip evidence.
package reasonreadfixture

import "github.com/3rkes/ci-verification-layer/services/selection/reasonevidence"

// Batch binds the requested test keys to the decision that omitted them.
type Batch struct {
	Decision reasonevidence.DecisionID
	Tests    []reasonevidence.TestID
}

// Read returns reasons in request order. Every failure discards the entire batch.
func Read(store reasonevidence.Store, decision reasonevidence.DecisionID, batch Batch) ([]reasonevidence.Reason, error) {
	if store == nil || decision == "" || decision != batch.Decision {
		return nil, reasonevidence.ErrFullSuite
	}
	reasons := make([]reasonevidence.Reason, 0, len(batch.Tests))
	seen := make(map[reasonevidence.TestID]bool, len(batch.Tests))
	for _, test := range batch.Tests {
		if test == "" || seen[test] {
			return nil, reasonevidence.ErrFullSuite
		}
		seen[test] = true
		reason, err := store.Lookup(decision, test)
		if err != nil {
			return nil, reasonevidence.ErrFullSuite
		}
		switch reason.Rule {
		case reasonevidence.OutsideGraph:
			if reason.Score != nil {
				return nil, reasonevidence.ErrFullSuite
			}
		case reasonevidence.ModelScore:
			if reason.Score == nil || !(*reason.Score >= 0 && *reason.Score <= 1) {
				return nil, reasonevidence.ErrFullSuite
			}
			score := *reason.Score
			reason.Score = &score
		default:
			return nil, reasonevidence.ErrFullSuite
		}
		reasons = append(reasons, reason)
	}
	return reasons, nil
}

package retryreconcile

import "math/big"

// Coverage holds exact minutes for display. Nil means unknown. Observed
// values describe timed jobs only. RetryLower counts verified retries.
type Coverage struct {
	Observed        *big.Rat
	ObservedRetry   *big.Rat
	RetryLower      *big.Rat
	FullWindow      *big.Rat
	FullWindowRetry *big.Rat
}

// DisplayCoverage separates traversal of the window from completeness of
// the job roster. Neither alone establishes that all jobs were measured.
func DisplayCoverage(rows []Row, traversalComplete, rosterComplete bool) (*Coverage, error) {
	result, err := Reconcile(rows)
	if err != nil {
		return nil, err
	}

	complete := traversalComplete && rosterComplete && len(result.Untimed) == 0
	if !complete && len(result.Untimed) == len(rows) {
		// Only a proven empty window can establish zero without a measurement.
		return &Coverage{}, nil
	}

	c := &Coverage{
		Observed:      result.Measured,
		ObservedRetry: result.ExactRetry,
		RetryLower:    result.RetryLower,
	}
	if complete {
		c.FullWindow = new(big.Rat).Set(result.Measured)
		if result.ExactRetry != nil {
			c.FullWindowRetry = new(big.Rat).Set(result.ExactRetry)
		}
	}
	return c, nil
}

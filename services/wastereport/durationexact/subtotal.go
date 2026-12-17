package durationexact

import (
	"errors"
	"fmt"
)

// MeasuredJob holds the observed endpoints of one job.
type MeasuredJob struct {
	Start Endpoint
	End   Endpoint
}

// VerifySubtotal returns the measured job nanoseconds only if their sum matches
// the canonical decimal claim and fits the inclusive maximum. Overlapping jobs
// count separately. This verifies only the supplied jobs, not window coverage.
func VerifySubtotal(jobs []MeasuredJob, maximum, claimed string) (string, error) {
	if len(jobs) == 0 {
		return "", errors.New("no measured jobs")
	}

	total := "0"
	for i, job := range jobs {
		elapsed, err := Between(job.Start, job.End, maximum)
		if err != nil {
			return "", fmt.Errorf("job %d: %w", i, err)
		}
		total, err = Add(total, elapsed, maximum)
		if err != nil {
			return "", fmt.Errorf("subtotal through job %d: %w", i, err)
		}
	}
	// Add emits canonical decimal, so equality also rejects malformed claims.
	if total != claimed {
		return "", errors.New("observed subtotal does not match measured jobs")
	}
	return total, nil
}

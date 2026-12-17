package wasteflake

import (
	"errors"
	"math"
	"strings"
)

// HistoryRollup describes submitted evidence only. IncompleteAttempts counts
// attempts flagged by RollupJobs, including those whose own sums overflow.
// OverflowedAttempts excludes individual input overflows and overflow arising
// only when combining attempts.
type HistoryRollup struct {
	Attempts, Jobs, Conflicts              int
	IncompleteAttempts, OverflowedAttempts int
	Status                                 SubtotalStatus
	KnownFlakyMS                           *int64
}

// RollupHistory combines all deliveries for one repository. The caller selects
// the reporting window. A measured subtotal includes usable partial evidence
// and says nothing about missing jobs or attempts.
func RollupHistory(expectedRepo string, input []JobSummary) (HistoryRollup, error) {
	if strings.TrimSpace(expectedRepo) == "" {
		return HistoryRollup{}, errors.New("missing expected repository")
	}
	groups := make(map[JobScope][]JobSummary)
	for _, s := range input {
		if s.Scope.Repo != expectedRepo {
			return HistoryRollup{}, errors.New("job outside expected repository")
		}
		attempt := s.Scope
		attempt.JobID = ""
		groups[attempt] = append(groups[attempt], s)
	}

	r := HistoryRollup{Attempts: len(groups), Status: SubtotalUnavailable}
	var sum int64
	for _, group := range groups {
		a, err := RollupJobs(group)
		if err != nil {
			return HistoryRollup{}, err
		}
		r.Jobs += a.Jobs
		r.Conflicts += a.Conflicts
		if a.SubmittedIncomplete {
			r.IncompleteAttempts++
		}
		// Keep validating and counting attempts even after the sum overflows.
		switch a.Status {
		case SubtotalOverflow:
			r.OverflowedAttempts++
			r.Status = SubtotalOverflow
		case SubtotalMeasured:
			if r.Status == SubtotalOverflow || *a.KnownFlakyMS > math.MaxInt64-sum {
				r.Status = SubtotalOverflow
				continue
			}
			sum += *a.KnownFlakyMS
			r.Status = SubtotalMeasured
		}
	}
	if r.Status == SubtotalMeasured {
		r.KnownFlakyMS = &sum
	}
	return r, nil
}

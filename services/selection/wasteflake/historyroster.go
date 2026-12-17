package wasteflake

import "errors"

// HistoryRosterRollup separates all submissions from jobs on the roster.
// An attempt is present if any job shares its repository, head, run and
// attempt identity. Job presence also requires an exact job ID match.
// Missing and unexpected counts apply only when RosterAvailable is true.
type HistoryRosterRollup struct {
	Submitted, Matched                  HistoryRollup
	RosterAvailable                     bool
	MissingAttempts, UnexpectedAttempts int
	MissingJobs, UnexpectedJobs         int
	ExpectedTotalSupported              bool
}

// RollupHistoryWithRoster checks one repository's reporting window against
// an independent list of expected jobs. Nil means no inventory was supplied.
// Only a nonempty exact match with complete measurements supports a total.
func RollupHistoryWithRoster(expectedRepo string, input []JobSummary, expected []JobScope) (HistoryRosterRollup, error) {
	submitted, err := RollupHistory(expectedRepo, input)
	if err != nil {
		return HistoryRosterRollup{}, err
	}
	r := HistoryRosterRollup{Submitted: submitted, RosterAvailable: expected != nil, Matched: HistoryRollup{Status: SubtotalUnavailable}}
	if expected == nil {
		return r, nil
	}

	jobs := make(map[JobScope]bool, len(expected))
	missing := make(map[JobScope]bool)
	for _, scope := range expected {
		if !scope.complete() || scope.Repo != expectedRepo || jobs[scope] {
			return HistoryRosterRollup{}, errors.New("invalid, duplicate or foreign expected job")
		}
		jobs[scope] = true
		scope.JobID = ""
		missing[scope] = true
	}
	expectedAttempts := len(missing)
	var matched []JobSummary
	for _, job := range input {
		attempt := job.Scope
		attempt.JobID = ""
		delete(missing, attempt)
		if jobs[job.Scope] {
			// Keep every delivery so conflicts survive reconciliation.
			matched = append(matched, job)
		}
	}
	r.Matched, err = RollupHistory(expectedRepo, matched)
	if err != nil {
		return HistoryRosterRollup{}, err
	}
	r.MissingAttempts = len(missing)
	r.UnexpectedAttempts = submitted.Attempts - (expectedAttempts - r.MissingAttempts)
	r.MissingJobs = len(jobs) - r.Matched.Jobs
	r.UnexpectedJobs = submitted.Jobs - r.Matched.Jobs
	r.ExpectedTotalSupported = r.MissingJobs == 0 && r.UnexpectedJobs == 0 &&
		r.Matched.IncompleteAttempts == 0 && r.Matched.Status == SubtotalMeasured
	return r, nil
}

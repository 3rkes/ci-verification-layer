package wasteflake

import (
	"errors"
	"math"
)

// JobSummary describes an already attributed matrix job.
type JobSummary struct {
	Scope        JobScope
	Status       SubtotalStatus
	KnownFlakyMS *int64
	Incomplete   bool
}

// JobRollup counts distinct submitted jobs only. It cannot establish that
// every job in the run was submitted. Status describes the observed sum of
// measured jobs. Input overflows are counted separately from sum overflow.
type JobRollup struct {
	Jobs, Conflicts, Measured, Unavailable, InputOverflows int
	Status                                                 SubtotalStatus
	KnownFlakyMS                                           *int64
	SubmittedIncomplete                                    bool
}

func (s JobSummary) valid() bool {
	switch s.Status {
	case SubtotalMeasured:
		return s.KnownFlakyMS != nil && *s.KnownFlakyMS >= 0
	case SubtotalUnavailable, SubtotalOverflow:
		return s.KnownFlakyMS == nil
	}
	return false
}

// RollupJobs resolves all conflicts before adding so that a quarantined
// measurement can never cause an order-dependent overflow.
func RollupJobs(input []JobSummary) (JobRollup, error) {
	r, err := RollupJobsWithRoster(input, nil)
	return r.Submitted, err
}

// RosterRollup keeps distinct submissions separate from observed evidence
// for expected jobs. Missing and Unexpected are meaningful only with a
// roster. Conflicting jobs are present but contribute no time.
type RosterRollup struct {
	Submitted, Matched     JobRollup
	RosterAvailable        bool
	Missing, Unexpected    int
	ExpectedTotalSupported bool
}

type resolvedJob struct {
	status               SubtotalStatus
	ms                   int64
	incomplete, conflict bool
}

// RollupJobsWithRoster compares one attempt with an independent inventory.
// A nil roster is unavailable. An empty roster has no measured total.
// Only an exact, nonempty roster with complete measurements supports a total.
func RollupJobsWithRoster(input []JobSummary, expected []JobScope) (RosterRollup, error) {
	var attempt JobScope
	accept := func(scope JobScope) bool {
		if !scope.complete() {
			return false
		}
		scope.JobID = ""
		if attempt == (JobScope{}) {
			attempt = scope
		}
		return scope == attempt
	}
	roster := make(map[JobScope]bool, len(expected))
	for _, scope := range expected {
		if !accept(scope) || roster[scope] {
			return RosterRollup{}, errors.New("invalid, duplicate or mismatched expected job")
		}
		roster[scope] = true
	}
	jobs := make(map[JobScope]resolvedJob)
	for _, s := range input {
		if !accept(s.Scope) || !s.valid() {
			return RosterRollup{}, errors.New("invalid job summary or mismatched run attempt")
		}
		v := resolvedJob{status: s.Status, incomplete: s.Incomplete}
		if s.KnownFlakyMS != nil {
			v.ms = *s.KnownFlakyMS
		}
		if prev, ok := jobs[s.Scope]; ok && prev != v {
			v = resolvedJob{conflict: true}
		}
		jobs[s.Scope] = v
	}

	r := RosterRollup{Submitted: sumJobs(jobs, nil), RosterAvailable: expected != nil}
	r.Matched = JobRollup{Status: SubtotalUnavailable, SubmittedIncomplete: true}
	if r.RosterAvailable {
		r.Matched = sumJobs(jobs, roster)
		r.Missing = len(roster) - r.Matched.Jobs
		r.Unexpected = len(jobs) - r.Matched.Jobs
		r.ExpectedTotalSupported = r.Missing == 0 && r.Unexpected == 0 && !r.Matched.SubmittedIncomplete
	}
	return r, nil
}

func sumJobs(jobs map[JobScope]resolvedJob, filter map[JobScope]bool) JobRollup {
	r := JobRollup{Status: SubtotalUnavailable}
	var sum int64
	for scope, j := range jobs {
		if filter != nil && !filter[scope] {
			continue
		}
		r.Jobs++
		if j.incomplete || j.status != SubtotalMeasured {
			r.SubmittedIncomplete = true
		}
		switch {
		case j.conflict:
			r.Conflicts++
		case j.status == SubtotalUnavailable:
			r.Unavailable++
		case j.status == SubtotalOverflow:
			r.InputOverflows++
		default:
			r.Measured++
			if r.Status == SubtotalOverflow || j.ms > math.MaxInt64-sum {
				r.Status = SubtotalOverflow
				r.SubmittedIncomplete = true
				continue
			}
			sum += j.ms
			r.Status = SubtotalMeasured
		}
	}
	if r.Status == SubtotalMeasured {
		r.KnownFlakyMS = &sum
	}
	if r.Jobs == 0 {
		r.SubmittedIncomplete = true
	}
	return r
}

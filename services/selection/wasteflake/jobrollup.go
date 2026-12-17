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
	type job struct {
		status               SubtotalStatus
		ms                   int64
		incomplete, conflict bool
	}
	jobs := make(map[JobScope]job)
	var attempt JobScope
	for i, s := range input {
		run := s.Scope
		run.JobID = ""
		if i == 0 {
			attempt = run
		}
		if run != attempt || !s.Scope.complete() || !s.valid() {
			return JobRollup{}, errors.New("invalid job summary or mismatched run attempt")
		}
		v := job{status: s.Status, incomplete: s.Incomplete}
		if s.KnownFlakyMS != nil {
			v.ms = *s.KnownFlakyMS
		}
		if prev, ok := jobs[s.Scope]; ok && prev != v {
			v = job{conflict: true}
		}
		jobs[s.Scope] = v
	}

	r := JobRollup{Jobs: len(jobs), Status: SubtotalUnavailable, SubmittedIncomplete: len(jobs) == 0}
	var sum int64
	for _, j := range jobs {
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
	return r, nil
}

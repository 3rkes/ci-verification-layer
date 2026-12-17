package wasteflake

// JobConflictReport counts each conflicting scope once in Rollup.Conflicts
// and once per differing field. Only measured values can disagree on duration.
type JobConflictReport struct {
	Rollup                         JobRollup
	Status, DurationMS, Incomplete int
}

// DiagnoseJobConflicts preserves RollupJobs validation and clean subtotals.
func DiagnoseJobConflicts(input []JobSummary) (JobConflictReport, error) {
	rollup, err := RollupJobs(input)
	if err != nil {
		return JobConflictReport{}, err
	}
	report := JobConflictReport{Rollup: rollup}
	if rollup.Conflicts == 0 {
		return report, nil
	}

	type evidence struct {
		firstStatus                  SubtotalStatus
		firstIncomplete              bool
		firstMS                      *int64
		status, duration, incomplete bool
	}
	jobs := make(map[JobScope]*evidence, rollup.Jobs)
	for _, s := range input {
		e := jobs[s.Scope]
		if e == nil {
			jobs[s.Scope] = &evidence{firstStatus: s.Status, firstIncomplete: s.Incomplete, firstMS: s.KnownFlakyMS}
			continue
		}
		e.status = e.status || s.Status != e.firstStatus
		e.incomplete = e.incomplete || s.Incomplete != e.firstIncomplete
		// The first delivery may have no measurement. Keep the first
		// measured value independently of the initial status.
		if s.KnownFlakyMS != nil {
			if e.firstMS == nil {
				e.firstMS = s.KnownFlakyMS
			}
			e.duration = e.duration || *s.KnownFlakyMS != *e.firstMS
		}
	}
	for _, e := range jobs {
		if e.status {
			report.Status++
		}
		if e.duration {
			report.DurationMS++
		}
		if e.incomplete {
			report.Incomplete++
		}
	}
	return report, nil
}

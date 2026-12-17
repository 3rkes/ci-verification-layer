package wasteoverlap

import (
	"errors"
	"sort"
)

// WorkerCapReport measures complete spans. Peak and AboveLimitMS are lower
// bounds when Incomplete is nonzero. Nil means the value is unknown.
type WorkerCapReport struct {
	Peak, Incomplete int
	AboveLimitMS     *int64
	Compliant        *bool
}

// CheckWorkerCap checks distinct attempts in one pool on one clock.
// A nil limit means there is no independent evidence of capacity.
func CheckWorkerCap(rows []Interval, limit *int) (WorkerCapReport, error) {
	if limit != nil && *limit <= 0 {
		return WorkerCapReport{}, errors.New("worker limit must be positive")
	}
	var report WorkerCapReport
	changes := make(map[int64]int)
	for _, row := range rows {
		start, end := row.StartMS, row.EndMS
		if (start != nil && *start < 0) || (end != nil && *end < 0) {
			return WorkerCapReport{}, errors.New("negative offset")
		}
		if start == nil || end == nil {
			report.Incomplete++
			continue
		}
		if *start > *end {
			return WorkerCapReport{}, errors.New("reversed interval")
		}
		changes[*start]++
		changes[*end]--
	}

	times := make([]int64, 0, len(changes))
	for t := range changes {
		times = append(times, t)
	}
	sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
	var previous, above int64
	active := 0
	for _, t := range times {
		// Charge [previous,t) once, then apply all coincident boundaries together.
		if limit != nil && active > *limit {
			above += t - previous
		}
		active += changes[t]
		report.Peak = max(report.Peak, active)
		previous = t
	}
	if limit != nil {
		report.AboveLimitMS = &above
		if above > 0 || report.Incomplete == 0 {
			ok := above == 0
			report.Compliant = &ok
		}
	}
	return report, nil
}

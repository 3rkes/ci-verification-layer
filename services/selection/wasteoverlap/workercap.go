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
	d, err := CheckWorkerCapDetailed(rows, limit)
	if err != nil {
		return WorkerCapReport{}, err
	}
	legacy := WorkerCapReport{d.Peak, d.Incomplete, d.AboveLimitMS, d.Compliant}
	// Historically a known limit yielded zero excess even without timed rows.
	if limit != nil && d.OccupiedMS == nil {
		legacy.AboveLimitMS = new(int64)
		if len(rows) == 0 {
			ok := true
			legacy.Compliant = &ok
		}
	}
	return legacy, nil
}

// WorkerCapDetail describes observed wall time only. With incomplete attempts,
// time observed within the limit could move above it. A false Compliant proves
// a violation even then. Nil fields indicate insufficient evidence.
type WorkerCapDetail struct {
	Peak, Incomplete                        int
	OccupiedMS, WithinLimitMS, AboveLimitMS *int64
	Compliant                               *bool
}

// CheckWorkerCapDetailed partitions the union of timed attempts in one pool
// on one clock. Only an independently known limit permits a partition.
func CheckWorkerCapDetailed(rows []Interval, limit *int) (WorkerCapDetail, error) {
	if limit != nil && *limit <= 0 {
		return WorkerCapDetail{}, errors.New("worker limit must be positive")
	}
	changes := make(map[int64]int)
	for _, row := range rows {
		start, end := row.StartMS, row.EndMS
		if (start != nil && *start < 0) || (end != nil && *end < 0) {
			return WorkerCapDetail{}, errors.New("negative offset")
		}
		if start == nil || end == nil {
			continue
		}
		changes[*start]++
		changes[*end]--
	}

	occupancy, err := ExactOccupancy(rows)
	if err != nil {
		return WorkerCapDetail{}, err
	}
	report := WorkerCapDetail{OccupiedMS: occupancy.OccupiedMS, Incomplete: occupancy.Unassigned}
	if report.OccupiedMS == nil {
		return report, nil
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
		within := *report.OccupiedMS - above
		report.WithinLimitMS = &within
		report.AboveLimitMS = &above
		if above > 0 || report.Incomplete == 0 {
			ok := above == 0
			report.Compliant = &ok
		}
	}
	return report, nil
}

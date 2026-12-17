// Package projectionrostercheck checks an offline job projection against a pinned roster.
package projectionrostercheck

import "math"

type Identity struct {
	Repo, Revision, Run, Job string
	Attempt                  int
}

type Delivery struct {
	Identity
	Seconds *int64 // nil means unknown, including when other jobs have measurements.
}

type Reason string

const (
	Complete        Reason = "complete"
	RosterMismatch  Reason = "roster_mismatch"
	ConflictingTime Reason = "incomplete_conflicting_duration"
	InvalidDuration Reason = "invalid_duration"
)

type Summary struct {
	Reason                             Reason
	Expected, Observed, Missing, Extra int
	Timed                              int
	MeasuredSeconds                    int64
}

// Check compares exact membership independently of the measured subtotal.
// Repeated deliveries of an identity must agree on its duration.
// Any negative delivery or overflow of the undisputed subtotal invalidates
// all timing evidence. InvalidDuration outranks ConflictingTime, which
// outranks RosterMismatch. Membership counts are retained in every case.
func Check(roster []Identity, deliveries []Delivery) Summary {
	expected := make(map[Identity]bool)
	for _, id := range roster {
		expected[id] = true
	}
	observed := make(map[Identity]*int64)
	conflicts := make(map[Identity]bool)
	negative := false
	for _, row := range deliveries {
		if row.Seconds != nil && *row.Seconds < 0 {
			negative = true
		}
		if prior, exists := observed[row.Identity]; exists {
			if (prior == nil) != (row.Seconds == nil) || (prior != nil && *prior != *row.Seconds) {
				conflicts[row.Identity] = true
			}
		}
		observed[row.Identity] = row.Seconds
	}

	s := Summary{Reason: Complete, Expected: len(expected), Observed: len(observed)}
	for id := range expected {
		if _, exists := observed[id]; !exists {
			s.Missing++
		}
	}
	for id := range observed {
		if !expected[id] {
			s.Extra++
		}
	}
	if negative {
		s.Reason = InvalidDuration
		return s
	}

	var total int64
	var timed int
	for id, seconds := range observed {
		if seconds == nil || conflicts[id] {
			continue
		}
		if *seconds > math.MaxInt64-total {
			s.Reason = InvalidDuration
			return s
		}
		total += *seconds
		timed++
	}
	s.Timed, s.MeasuredSeconds = timed, total
	if s.Missing+s.Extra > 0 {
		s.Reason = RosterMismatch
	}
	if len(conflicts) > 0 {
		s.Reason = ConflictingTime
	}
	return s
}

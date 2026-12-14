// Package projectionrostercheck checks an offline job projection against a pinned roster.
package projectionrostercheck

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
)

type Summary struct {
	Reason                             Reason
	Expected, Observed, Missing, Extra int
	Timed                              int
	MeasuredSeconds                    int64
}

// Check compares exact membership independently of the measured subtotal.
// Repeated deliveries of an identity must agree on its duration.
func Check(roster []Identity, deliveries []Delivery) Summary {
	expected := make(map[Identity]bool)
	for _, id := range roster {
		expected[id] = true
	}
	observed := make(map[Identity]*int64)
	conflicts := make(map[Identity]bool)
	for _, row := range deliveries {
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
	for id, seconds := range observed {
		if !expected[id] {
			s.Extra++
		}
		if seconds != nil && !conflicts[id] {
			s.Timed++
			s.MeasuredSeconds += *seconds
		}
	}
	if s.Missing+s.Extra > 0 {
		s.Reason = RosterMismatch
	}
	if len(conflicts) > 0 {
		s.Reason = ConflictingTime
	}
	return s
}

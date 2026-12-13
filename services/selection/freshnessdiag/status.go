// Package freshnessdiag projects offline coverage timing evidence into a diagnostic.
package freshnessdiag

import "time"

// Status describes freshness without carrying paths, test IDs or timestamps.
type Status string

const (
	Unavailable Status = "unavailable"
	Future      Status = "future"
	Expired     Status = "expired"
	Usable      Status = "usable"
)

// Project classifies evidence using an explicit clock and exclusive age limit.
func Project(clock, lastFullRun *time.Time, limit time.Duration) Status {
	if clock == nil || lastFullRun == nil || clock.IsZero() || lastFullRun.IsZero() || limit <= 0 {
		return Unavailable
	}
	age := clock.Sub(*lastFullRun)
	switch {
	case age < 0:
		return Future
	case age >= limit:
		return Expired
	default:
		return Usable
	}
}

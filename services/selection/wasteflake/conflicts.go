package wasteflake

import "reflect"

// ConflictCounts counts each conflicting key once overall and once per differing field.
type ConflictCounts struct {
	ConflictingKeys                          int
	Result, ObservedAt, DurationMS, Coverage int
}

// CountConflicts compares payloads within each key of a single job's ledger.
func CountConflicts(entries map[Key]*Entry) ConflictCounts {
	var counts ConflictCounts
	for _, entry := range entries {
		if entry == nil || len(entry.Observations) < 2 {
			continue
		}
		base := entry.Observations[0]
		var result, observedAt, duration, coverage bool
		for _, variant := range entry.Observations[1:] {
			result = result || variant.Result != base.Result
			observedAt = observedAt || variant.ObservedAt != base.ObservedAt
			duration = duration || !reflect.DeepEqual(variant.DurationMS, base.DurationMS)
			coverage = coverage || !reflect.DeepEqual(variant.Coverage, base.Coverage)
		}
		if result || observedAt || duration || coverage {
			counts.ConflictingKeys++
		}
		if result {
			counts.Result++
		}
		if observedAt {
			counts.ObservedAt++
		}
		if duration {
			counts.DurationMS++
		}
		if coverage {
			counts.Coverage++
		}
	}
	return counts
}

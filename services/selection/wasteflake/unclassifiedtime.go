package wasteflake

import "math"

// UnclassifiedTime counts measured occurrences awaiting a usable label.
// UnresolvedMS is nil for no measurements or overflow. Counts remain exact.
type UnclassifiedTime struct {
	MissingLabels     int
	UnsupportedLabels int
	UnresolvedMS      *int64
	Overflow          bool
}

// MeasureUnclassifiedTime takes Attribute's report and the same label map
// for one bound job. Redeliveries contribute no additional time.
func MeasureUnclassifiedTime(report Report, labels map[Key]string) UnclassifiedTime {
	var result UnclassifiedTime
	var total int64
	for key, entry := range report.Entries {
		if entry == nil || len(entry.Observations) != 1 {
			continue
		}
		ms := entry.Observations[0].DurationMS
		if ms == nil || *ms < 0 {
			continue
		}
		label, present := labels[key]
		if label == "flaky" || label == "non_flaky" {
			continue
		}
		if present {
			result.UnsupportedLabels++
		} else {
			result.MissingLabels++
		}
		if *ms > math.MaxInt64-total {
			result.Overflow = true
		} else if !result.Overflow {
			total += *ms
		}
	}
	if !result.Overflow && result.MissingLabels+result.UnsupportedLabels > 0 {
		result.UnresolvedMS = &total
	}
	return result
}

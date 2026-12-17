package wasteoverlap

// FlakyUncertainty partitions the flaky-only bounds gap into disjoint spans.
// Neither bucket includes time with known non-flaky activity.
type FlakyUncertainty struct {
	FlakyCoactivityBounds
	UnknownWithFlakyMS, UnknownOnlyMS int64
}

// SummarizeFlakyUncertainty accepts the same rows and labels as
// SummarizeFlakyCoactivityBounds. Concurrent unknowns count once.
func SummarizeFlakyUncertainty(rows []Interval, labels []string) (FlakyUncertainty, error) {
	bounds, err := SummarizeFlakyCoactivityBounds(rows, labels)
	if err != nil {
		return FlakyUncertainty{}, err
	}
	result := FlakyUncertainty{FlakyCoactivityBounds: bounds}
	gap := bounds.FlakyOnlyUpperMS - bounds.FlakyOnlyLowerMS
	if gap == 0 {
		return result, nil
	}

	// Removing all unknown rows loses exactly the spans with no known work.
	// A positive gap guarantees at least one measured interval.
	var known []Interval
	for i, label := range labels {
		if label != "unknown" {
			known = append(known, rows[i])
		}
	}
	observed, err := ExactOccupancy(known)
	if err != nil {
		return FlakyUncertainty{}, err
	}
	result.UnknownOnlyMS = *bounds.OccupiedMS
	if observed.OccupiedMS != nil {
		result.UnknownOnlyMS -= *observed.OccupiedMS
	}
	result.UnknownWithFlakyMS = gap - result.UnknownOnlyMS
	return result, nil
}

package wasteflake

import "math"

// FlakyConcentration describes observed flaky time only. When Incomplete,
// the largest measured group need not be the largest in the full job.
// Each amount is nil unless its corresponding status is SubtotalMeasured.
type FlakyConcentration struct {
	MeasuredGroups  int
	MaximumMS       *int64
	MaximumStatus   SubtotalStatus
	GroupsAtMaximum int
	KnownFlakyMS    *int64
	TotalStatus     SubtotalStatus
	Incomplete      bool
}

// SummarizeFlakyConcentration combines attempts of each exact runner and
// test ID within one validated job without disclosing either identifier.
func SummarizeFlakyConcentration(expected JobScope, events JobEvents, labels JobClassifications) (FlakyConcentration, error) {
	report, err := AttributeJob(expected, events, labels)
	if err != nil {
		return FlakyConcentration{}, err
	}
	result := FlakyConcentration{
		Incomplete: report.Incomplete, KnownFlakyMS: report.KnownFlakyMS,
		MaximumStatus: SubtotalUnavailable, TotalStatus: SubtotalUnavailable,
	}
	type group struct{ runner, testID string }
	sums := make(map[group]int64)
	for k, entry := range report.Entries {
		if len(entry.Observations) != 1 || labels.Labels[k] != "flaky" {
			continue
		}
		ms := entry.Observations[0].DurationMS
		if ms == nil || *ms < 0 {
			continue
		}
		id := group{k.Runner, k.TestID}
		if *ms > math.MaxInt64-sums[id] {
			// Keep scanning for distinct groups even when the maximum is lost.
			result.MaximumStatus = SubtotalOverflow
			continue
		}
		sums[id] += *ms
	}
	result.MeasuredGroups = len(sums)
	if len(sums) == 0 {
		return result, nil
	}
	// AttributeJob retains all entries even when the overall sum overflows.
	result.TotalStatus = SubtotalMeasured
	if report.KnownFlakyMS == nil {
		result.TotalStatus = SubtotalOverflow
	}
	if result.MaximumStatus == SubtotalOverflow {
		return result, nil
	}
	result.MaximumStatus = SubtotalMeasured
	var maximum int64
	for _, sum := range sums {
		switch {
		case sum > maximum:
			maximum, result.GroupsAtMaximum = sum, 1
		case sum == maximum:
			result.GroupsAtMaximum++
		}
	}
	result.MaximumMS = &maximum
	return result, nil
}

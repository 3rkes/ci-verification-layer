package wasteflake

import "math"

// FlakyResultTime counts unique flaky occurrences, including untimed ones.
// KnownFlakyMS sums only measured durations and is nil unless Status is measured.
type FlakyResultTime struct {
	Count, Untimed int
	KnownFlakyMS   *int64
	Status         SubtotalStatus
}

// FlakyResultSummary retains incompleteness across the entire job ledger.
type FlakyResultSummary struct {
	Failed, Passed, Other, Overall FlakyResultTime
	Incomplete                     bool
}

// SummarizeFlakyResults partitions explicitly classified, unambiguous occurrences
// by observed outcome. The durations imply neither causation nor avoidable time.
func SummarizeFlakyResults(expected JobScope, events JobEvents, labels JobClassifications) (FlakyResultSummary, error) {
	ledger, err := AttributeJob(expected, events, labels)
	if err != nil {
		return FlakyResultSummary{}, err
	}
	empty := FlakyResultTime{Status: SubtotalUnavailable}
	summary := FlakyResultSummary{
		Failed: empty, Passed: empty, Other: empty, Overall: empty,
		Incomplete: ledger.Incomplete,
	}
	for key, entry := range ledger.Entries {
		if len(entry.Observations) != 1 || labels.Labels[key] != "flaky" {
			continue
		}
		event := entry.Observations[0]
		bucket := &summary.Other
		switch event.Result {
		case "failed":
			bucket = &summary.Failed
		case "passed":
			bucket = &summary.Passed
		}
		bucket.addDuration(event.DurationMS)
		summary.Overall.addDuration(event.DurationMS)
	}
	return summary, nil
}

func (b *FlakyResultTime) addDuration(ms *int64) {
	b.Count++
	if ms == nil || *ms < 0 {
		b.Untimed++
		return
	}
	if b.Status == SubtotalOverflow {
		return
	}
	if b.KnownFlakyMS == nil {
		b.KnownFlakyMS = new(int64)
		b.Status = SubtotalMeasured
	}
	if *ms > math.MaxInt64-*b.KnownFlakyMS {
		b.KnownFlakyMS = nil
		b.Status = SubtotalOverflow
		return
	}
	*b.KnownFlakyMS += *ms
}

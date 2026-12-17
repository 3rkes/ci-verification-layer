package wasteflake

import "math"

// AttemptTime counts unambiguous flaky occurrences, including Untimed.
// KnownFlakyMS sums measured durations only and is nil unless Status is measured.
type AttemptTime struct {
	Occurrences, Untimed int
	Status               SubtotalStatus
	KnownFlakyMS         *int64
}

// FlakyAttemptTimes splits observed time by test attempt number. A later
// attempt implies neither a complete history nor avoidable retry cost.
type FlakyAttemptTimes struct {
	First, Later AttemptTime
}

// AttributeJobAttempts returns AttributeJob's ledger unchanged alongside
// independent subtotals for first and later attempts using the resolved labels.
func AttributeJobAttempts(expected JobScope, events JobEvents, labels JobClassifications) (Report, FlakyAttemptTimes, error) {
	report, err := AttributeJob(expected, events, labels)
	if err != nil {
		return Report{}, FlakyAttemptTimes{}, err
	}
	times := FlakyAttemptTimes{
		First: AttemptTime{Status: SubtotalUnavailable},
		Later: AttemptTime{Status: SubtotalUnavailable},
	}
	for k, entry := range report.Entries {
		if len(entry.Observations) != 1 || labels.Labels[k] != "flaky" {
			continue
		}
		bucket := &times.First
		if k.TestAttempt > 1 {
			bucket = &times.Later
		}
		bucket.add(entry.Observations[0].DurationMS)
	}
	return report, times, nil
}

func (b *AttemptTime) add(ms *int64) {
	b.Occurrences++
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

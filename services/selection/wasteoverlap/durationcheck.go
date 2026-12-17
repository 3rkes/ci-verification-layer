package wasteoverlap

import (
	"errors"
	"math"
)

// DurationSample pairs endpoints and an independently reported elapsed time
// for the same span of one distinct attempt. Nil means unmeasured.
type DurationSample struct {
	Interval  Interval
	ElapsedMS *int64
}

// DurationCounts classifies attempts without retaining individual measurements.
type DurationCounts struct {
	Agreement, Disagreement, Unavailable int
}

// DurationTotal sums nonnegative measurements. MS is meaningful only when
// Observed is true and Overflow is false. A measured zero is observed.
type DurationTotal struct {
	MS                 int64
	Observed, Overflow bool
}

func (t *DurationTotal) add(ms int64) {
	t.Observed = true
	if t.Overflow || ms > math.MaxInt64-t.MS {
		t.MS = 0
		t.Overflow = true
		return
	}
	t.MS += ms
}

// DurationDetails partitions reported active test time, excluding missing
// elapsed values. Longer and Shorter sum the positive differences in each
// direction across contradicted rows, without cancellation.
type DurationDetails struct {
	Counts                                 DurationCounts
	Corroborated, Contradicted, Unverified DurationTotal
	Longer, Shorter                        DurationTotal
}

// CheckDurations returns the counts from CheckDurationsDetailed.
func CheckDurations(samples []DurationSample) (DurationCounts, error) {
	report, err := CheckDurationsDetailed(samples)
	return report.Counts, err
}

// CheckDurationsDetailed compares exact milliseconds. Invalid measurements
// void the batch even if their counterpart is missing. Overflow affects only
// the individual total. Neither counts nor validation depend on the sums.
func CheckDurationsDetailed(samples []DurationSample) (DurationDetails, error) {
	var report DurationDetails
	for _, sample := range samples {
		start, end, elapsed := sample.Interval.StartMS, sample.Interval.EndMS, sample.ElapsedMS
		switch {
		case (start != nil && *start < 0) || (end != nil && *end < 0) || (elapsed != nil && *elapsed < 0):
			return DurationDetails{}, errors.New("negative time measurement")
		case start != nil && end != nil && *end < *start:
			return DurationDetails{}, errors.New("reversed interval")
		case elapsed == nil:
			report.Counts.Unavailable++
		case start == nil || end == nil:
			report.Counts.Unavailable++
			report.Unverified.add(*elapsed)
		default:
			span := *end - *start
			if span == *elapsed {
				report.Counts.Agreement++
				report.Corroborated.add(*elapsed)
				continue
			}
			report.Counts.Disagreement++
			report.Contradicted.add(*elapsed)
			report.Longer.add(max(*elapsed-span, 0))
			report.Shorter.add(max(span-*elapsed, 0))
		}
	}
	return report, nil
}

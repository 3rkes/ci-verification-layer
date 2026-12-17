package wasteoverlap

import "errors"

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

// CheckDurations compares exact milliseconds. Any invalid measurement
// invalidates the entire batch, even when its counterpart is missing.
func CheckDurations(samples []DurationSample) (DurationCounts, error) {
	var counts DurationCounts
	for _, sample := range samples {
		start, end, elapsed := sample.Interval.StartMS, sample.Interval.EndMS, sample.ElapsedMS
		switch {
		case (start != nil && *start < 0) || (end != nil && *end < 0) || (elapsed != nil && *elapsed < 0):
			return DurationCounts{}, errors.New("negative time measurement")
		case start != nil && end != nil && *end < *start:
			return DurationCounts{}, errors.New("reversed interval")
		case start == nil || end == nil || elapsed == nil:
			counts.Unavailable++
		case *end-*start == *elapsed:
			counts.Agreement++
		default:
			counts.Disagreement++
		}
	}
	return counts, nil
}

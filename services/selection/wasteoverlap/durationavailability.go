package wasteoverlap

// DurationAvailability partitions Details.Counts.Unavailable. Details.Unverified
// sums reported elapsed-only values. EndpointOnlySpan sums complete spans
// without reported elapsed time, counting each attempt independently.
type DurationAvailability struct {
	Details                             DurationDetails
	ElapsedOnly, EndpointsOnly, Neither int
	EndpointOnlySpan                    DurationTotal
}

// SummarizeDurationAvailability explains missing comparisons. Invalid samples
// void the batch. Overflow affects only the corresponding total.
func SummarizeDurationAvailability(samples []DurationSample) (DurationAvailability, error) {
	details, err := CheckDurationsDetailed(samples)
	if err != nil {
		return DurationAvailability{}, err
	}

	report := DurationAvailability{Details: details}
	for _, sample := range samples {
		start, end := sample.Interval.StartMS, sample.Interval.EndMS
		complete := start != nil && end != nil
		switch {
		case complete && sample.ElapsedMS == nil:
			report.EndpointsOnly++
			report.EndpointOnlySpan.add(*end - *start)
		case !complete && sample.ElapsedMS != nil:
			report.ElapsedOnly++
		case !complete:
			report.Neither++
		}
	}
	return report, nil
}

package wasteoverlap

// EndpointGaps partitions unassigned attempts into mutually exclusive counts.
type EndpointGaps struct {
	MissingStartOnly int
	MissingEndOnly   int
	MissingBoth      int
}

// SummarizeWithGaps returns the timing report and a breakdown of its unassigned attempts.
func SummarizeWithGaps(tests []Interval, jobWallMS *int64) (Report, EndpointGaps, error) {
	report, err := Summarize(tests, jobWallMS)
	if err != nil {
		return Report{}, EndpointGaps{}, err
	}

	var gaps EndpointGaps
	for _, test := range tests {
		switch {
		case test.StartMS == nil && test.EndMS == nil:
			gaps.MissingBoth++
		case test.StartMS == nil:
			gaps.MissingStartOnly++
		case test.EndMS == nil:
			gaps.MissingEndOnly++
		}
	}
	return report, gaps, nil
}

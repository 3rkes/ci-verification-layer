package wasteoverlap

import "sort"

// WallVerdict compares only the observed union with an independent job duration.
type WallVerdict string

const (
	WallUnknown WallVerdict = "unknown"
	WallWithin  WallVerdict = "within"
	WallExceeds WallVerdict = "exceeds"
)

// SummarizeWithWallCheck assumes comparable millisecond clocks. WallWithin
// says nothing about unassigned attempts or the origin of the offsets.
func SummarizeWithWallCheck(tests []Interval, jobWallMS *int64) (Report, WallVerdict, error) {
	report, err := Summarize(tests, jobWallMS)
	if err != nil || jobWallMS == nil || report.Assigned == 0 {
		return report, WallUnknown, err
	}

	// Report seconds can round distinct millisecond totals to the same value.
	complete := make([]Interval, 0, report.Assigned)
	for _, test := range tests {
		if test.StartMS != nil && test.EndMS != nil {
			complete = append(complete, test)
		}
	}
	sort.Slice(complete, func(i, j int) bool { return *complete[i].StartMS < *complete[j].StartMS })
	var occupied, coveredEnd int64
	for _, test := range complete {
		if end := *test.EndMS; end > coveredEnd {
			occupied += end - max(coveredEnd, *test.StartMS)
			coveredEnd = end
		}
	}
	if occupied > *jobWallMS {
		return report, WallExceeds, nil
	}
	return report, WallWithin, nil
}

// Package wasteoverlap summarizes observed timing for a single job attempt.
package wasteoverlap

import (
	"fmt"
	"math"
	"sort"
)

// Interval holds optional millisecond offsets from a common origin.
type Interval struct{ StartMS, EndMS *int64 }

// Report contains subtotals over complete test intervals only. Nil means unknown.
type Report struct {
	KnownActiveSeconds, KnownOccupiedSeconds *float64
	JobWallSeconds                           *float64
	Assigned, Unassigned                     int
}

// Summarize takes one row per distinct test attempt and independently observed job wall time.
func Summarize(tests []Interval, jobWallMS *int64) (Report, error) {
	var report Report
	if jobWallMS != nil {
		if *jobWallMS < 0 {
			return Report{}, fmt.Errorf("negative job wall duration")
		}
		report.JobWallSeconds = seconds(*jobWallMS)
	}
	type span struct{ start, end int64 }
	var spans []span
	var active int64
	for i, test := range tests {
		if (test.StartMS != nil && *test.StartMS < 0) || (test.EndMS != nil && *test.EndMS < 0) {
			return Report{}, fmt.Errorf("negative offset for test %d", i)
		}
		if test.StartMS == nil || test.EndMS == nil {
			report.Unassigned++
			continue
		}
		start, end := *test.StartMS, *test.EndMS
		if end < start {
			return Report{}, fmt.Errorf("reversed interval for test %d", i)
		}
		duration := end - start
		if active > math.MaxInt64-duration {
			return Report{}, fmt.Errorf("active duration overflow")
		}
		active += duration
		spans = append(spans, span{start, end})
	}
	report.Assigned = len(spans)
	if len(spans) == 0 {
		return report, nil
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i].start < spans[j].start })
	var occupied, coveredEnd int64
	for _, s := range spans {
		if s.end > coveredEnd {
			occupied += s.end - max(s.start, coveredEnd)
			coveredEnd = s.end
		}
	}
	report.KnownActiveSeconds = seconds(active)
	report.KnownOccupiedSeconds = seconds(occupied)
	return report, nil
}

func seconds(ms int64) *float64 {
	value := float64(ms) / 1000
	return &value
}

// Package auditrounding formats offline synthetic waste-report timings.
package auditrounding

import (
	"fmt"
	"math"
)

// Report describes the measured subset. A nil MeasuredMS means no timing was known.
type Report struct {
	MeasuredMS *int64 `json:"measured_ms"`
	Measured   int    `json:"measured_count"`
	Unknown    int    `json:"unknown_count"`
	Duration   string `json:"duration"`
}

// Summarize sums synthetic milliseconds before rounding to hundredths of a minute.
// A nil timing is unknown. Zero is a measured duration.
func Summarize(timings []*int64) (Report, error) {
	r := Report{Duration: "unknown"}
	var sum int64
	for i, ms := range timings {
		if ms == nil {
			r.Unknown++
			continue
		}
		if *ms < 0 || *ms > math.MaxInt64-sum {
			return Report{}, fmt.Errorf("timing %d is negative or exceeds the supported total", i)
		}
		sum += *ms
		r.Measured++
	}
	if r.Measured > 0 {
		r.MeasuredMS = &sum
		hundredths := sum / 600
		if sum%600 >= 300 {
			hundredths++
		}
		if hundredths == 0 && sum > 0 {
			r.Duration = fmt.Sprintf("%d ms", sum)
		} else {
			r.Duration = fmt.Sprintf("%d.%02d min", hundredths/100, hundredths%100)
		}
	}
	return r, nil
}

// String includes the exact subtotal alongside its display duration.
func (r Report) String() string {
	exact := "unknown"
	if r.MeasuredMS != nil {
		exact = fmt.Sprintf("%d ms", *r.MeasuredMS)
	}
	return fmt.Sprintf("Synthetic measured duration: %s (exact: %s; measured: %d; unknown: %d)", r.Duration, exact, r.Measured, r.Unknown)
}

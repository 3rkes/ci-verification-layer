package main

import (
	"fmt"
	"math"
)

// withTotals publishes totals only after every requested value fits in an int.
func withTotals(r report, rows []change) (report, error) {
	total, priced, cost := 0, 0, 0
	coverage := "complete"
	hasPrice := false
	for _, row := range rows {
		if row.Minutes == nil || *row.Minutes < 0 {
			return report{}, fmt.Errorf("invalid fixture job minutes")
		}
		minutes := *row.Minutes
		if minutes > math.MaxInt-total {
			return report{}, fmt.Errorf("observed job minutes overflow")
		}
		total += minutes
		if row.Rate == nil {
			coverage = "partial"
			continue
		}
		rate := *row.Rate
		if rate < 0 {
			return report{}, fmt.Errorf("invalid fixture rate")
		}
		if r.Model == nil {
			continue
		}
		if minutes > math.MaxInt-priced {
			return report{}, fmt.Errorf("priced job minutes overflow")
		}
		priced += minutes
		hasPrice = true
		if rate != 0 && minutes > math.MaxInt/rate {
			return report{}, fmt.Errorf("modeled cost product overflow")
		}
		cents := minutes * rate
		if cents > math.MaxInt-cost {
			return report{}, fmt.Errorf("modeled cost sum overflow")
		}
		cost += cents
	}

	r.History = "complete"
	r.Minutes = &total
	if r.Model != nil {
		r.Model.Coverage, r.Model.Priced = coverage, &priced
		if hasPrice || len(rows) == 0 {
			r.Model.Cost = &cost
		}
	}
	return r, nil
}

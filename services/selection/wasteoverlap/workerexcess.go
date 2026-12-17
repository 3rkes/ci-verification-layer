package wasteoverlap

import (
	"maps"
	"math"
	"slices"
)

// WorkerExcessSummary retains the observed wall-time partition even when
// excess worker-milliseconds exceed int64. Incomplete attempts contribute
// no time, so measured excess is a lower bound when Incomplete is nonzero.
type WorkerExcessSummary struct {
	WorkerCapDetail
	ExcessWorkerMS *int64
}

// SummarizeWorkerExcess measures concurrent workers above a known limit
// in one pool on one clock. ExcessWorkerMS is nil for an unknown limit,
// no measured intervals, or overflow.
func SummarizeWorkerExcess(rows []Interval, limit *int) (WorkerExcessSummary, error) {
	detail, err := CheckWorkerCapDetailed(rows, limit)
	if err != nil {
		return WorkerExcessSummary{}, err
	}
	result := WorkerExcessSummary{WorkerCapDetail: detail}
	if detail.AboveLimitMS == nil {
		return result, nil
	}
	var total int64
	if *detail.AboveLimitMS == 0 {
		result.ExcessWorkerMS = &total
		return result, nil
	}

	changes := make(map[int64]int)
	for _, row := range rows {
		if row.StartMS != nil && row.EndMS != nil {
			changes[*row.StartMS]++
			changes[*row.EndMS]--
		}
	}
	var previous int64
	active := 0
	for _, t := range slices.Sorted(maps.Keys(changes)) {
		// Charge [previous,t) before applying coincident starts and ends.
		if active > *limit {
			excess := int64(active - *limit)
			span := t - previous
			// Check both the product and the sum against remaining headroom.
			if span > (math.MaxInt64-total)/excess {
				return result, nil
			}
			total += span * excess
		}
		active += changes[t]
		previous = t
	}
	result.ExcessWorkerMS = &total
	return result, nil
}

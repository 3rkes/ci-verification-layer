package wasteoverlap

import (
	"errors"
	"sort"
)

// Occupancy reports the union of complete intervals. Nil means none were measured.
type Occupancy struct {
	OccupiedMS *int64
	Unassigned int
}

// ExactOccupancy takes one interval per distinct attempt from a single job.
// Incomplete intervals are counted but contribute no time.
func ExactOccupancy(tests []Interval) (Occupancy, error) {
	type span struct{ start, end int64 }
	var spans []span
	var result Occupancy
	for _, row := range tests {
		if (row.StartMS != nil && *row.StartMS < 0) || (row.EndMS != nil && *row.EndMS < 0) {
			return Occupancy{}, errors.New("negative interval offset")
		}
		if row.StartMS == nil || row.EndMS == nil {
			result.Unassigned++
			continue
		}
		if *row.EndMS < *row.StartMS {
			return Occupancy{}, errors.New("reversed interval")
		}
		spans = append(spans, span{*row.StartMS, *row.EndMS})
	}
	if len(spans) == 0 {
		return result, nil
	}
	sort.Slice(spans, func(i, j int) bool { return spans[i].start < spans[j].start })
	// Each increment covers only new time, so the total never exceeds end.
	var total, end int64
	for _, s := range spans {
		if s.end > end {
			total += s.end - max(end, s.start)
			end = s.end
		}
	}
	result.OccupiedMS = &total
	return result, nil
}

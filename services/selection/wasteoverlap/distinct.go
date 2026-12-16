package wasteoverlap

import "fmt"

// Delivery identifies an occurrence within one already-bound job attempt.
type Delivery struct {
	OccurrenceID string
	Interval     Interval
}

// SummarizeDistinct counts each occurrence once. Conflicts are a subset of
// unassigned occurrences, even when a later delivery repeats the first one.
func SummarizeDistinct(rows []Delivery, jobWallMS *int64) (report Report, conflicts int, err error) {
	index := make(map[string]int)
	var tests []Interval
	for i, row := range rows {
		id, interval := row.OccurrenceID, row.Interval
		if id == "" {
			return Report{}, 0, fmt.Errorf("missing occurrence ID at delivery %d", i)
		}
		start, end := interval.StartMS, interval.EndMS
		if (start != nil && *start < 0) || (end != nil && *end < 0) {
			return Report{}, 0, fmt.Errorf("negative offset at delivery %d", i)
		}
		if start != nil && end != nil && *end < *start {
			return Report{}, 0, fmt.Errorf("reversed interval at delivery %d", i)
		}

		j, seen := index[id]
		if !seen {
			index[id] = len(tests)
			tests = append(tests, interval)
			continue
		}
		if j < 0 { // Already counted as conflicting.
			continue
		}
		prev := tests[j]
		if !sameOffset(prev.StartMS, start) || !sameOffset(prev.EndMS, end) {
			tests[j] = Interval{}
			index[id] = -1
			conflicts++
		}
	}
	report, err = Summarize(tests, jobWallMS)
	if err != nil {
		return Report{}, 0, err
	}
	return report, conflicts, nil
}

func sameOffset(a, b *int64) bool {
	return a == b || (a != nil && b != nil && *a == *b)
}

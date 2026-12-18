package wasteoverlap

import "fmt"

// Delivery identifies an occurrence within one already-bound job attempt.
type Delivery struct {
	OccurrenceID string
	Interval     Interval
}

// SummarizeDistinct counts each occurrence once. Conflicts are a subset of
// unassigned occurrences, even when a later delivery repeats the first one.
func SummarizeDistinct(rows []Delivery, jobWallMS *int64) (Report, int, error) {
	summary, err := SummarizeDistinctTiming(rows, jobWallMS)
	return summary.Report, summary.Conflicts, err
}

// DistinctTiming partitions unassigned occurrences into endpoint gaps and conflicts.
type DistinctTiming struct {
	Report
	Gaps      EndpointGaps
	Conflicts int
	Wall      WallVerdict
}

// SummarizeDistinctTiming excludes conflicting occurrences from both timing checks.
func SummarizeDistinctTiming(rows []Delivery, jobWallMS *int64) (DistinctTiming, error) {
	conflicts := 0
	index := make(map[string]int)
	for i, row := range rows {
		id, interval := row.OccurrenceID, row.Interval
		if id == "" {
			return DistinctTiming{}, fmt.Errorf("missing occurrence ID at delivery %d", i)
		}
		start, end := interval.StartMS, interval.EndMS
		if (start != nil && *start < 0) || (end != nil && *end < 0) {
			return DistinctTiming{}, fmt.Errorf("negative offset at delivery %d", i)
		}
		if start != nil && end != nil && *end < *start {
			return DistinctTiming{}, fmt.Errorf("reversed interval at delivery %d", i)
		}

		j, seen := index[id]
		if !seen {
			index[id] = i
			continue
		}
		if j < 0 { // Already counted as conflicting.
			continue
		}
		prev := rows[j].Interval
		if !sameOffset(prev.StartMS, start) || !sameOffset(prev.EndMS, end) {
			index[id] = -1
			conflicts++
		}
	}

	// Keep first deliveries in input order. A quarantined ID has no matching index.
	tests := make([]Interval, 0, len(index)-conflicts)
	for i, row := range rows {
		if index[row.OccurrenceID] == i {
			tests = append(tests, row.Interval)
		}
	}
	report, gaps, err := SummarizeWithGaps(tests, jobWallMS)
	if err != nil {
		return DistinctTiming{}, err
	}
	_, wall, err := SummarizeWithWallCheck(tests, jobWallMS)
	if err != nil {
		return DistinctTiming{}, err
	}
	report.Unassigned += conflicts
	return DistinctTiming{Report: report, Gaps: gaps, Conflicts: conflicts, Wall: wall}, nil
}

func sameOffset(a, b *int64) bool {
	return a == b || (a != nil && b != nil && *a == *b)
}

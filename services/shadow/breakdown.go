package shadow

import "slices"

// MissCount counts failed executions omitted for one exact test ID.
type MissCount struct {
	TestID string
	Count  int
}

// MissBreakdown describes one comparison. Rows retains source order and flaky
// classifications. ByID has one entry per distinct ID in first-seen order.
type MissBreakdown struct {
	Total int
	Rows  []Miss
	ByID  []MissCount
}

// BreakDownMisses summarizes ComputeMisses output without sharing its storage.
// Nil means unknown evidence. A supplied empty slice yields a known zero.
func BreakDownMisses(misses []Miss) *MissBreakdown {
	if misses == nil {
		return nil
	}
	result := &MissBreakdown{
		Total: len(misses),
		Rows:  slices.Clone(misses),
		ByID:  []MissCount{},
	}
	index := make(map[string]int)
	for _, miss := range misses {
		i, seen := index[miss.TestID]
		if !seen {
			i = len(result.ByID)
			index[miss.TestID] = i
			result.ByID = append(result.ByID, MissCount{TestID: miss.TestID})
		}
		result.ByID[i].Count++
	}
	return result
}

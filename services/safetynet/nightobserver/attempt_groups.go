package nightobserver

import "github.com/3rkes/ci-verification-layer/api/adapter"

// AttemptGroup contains all observed misses for one exact run attempt.
type AttemptGroup struct {
	Attempt adapter.Attempt
	Misses  []Miss
}

// GroupObservedMisses copies observed rows in encounter order, both across
// groups and within each group. An empty result says nothing about finality.
func GroupObservedMisses(r Receipt) []AttemptGroup {
	var groups []AttemptGroup
	indexes := make(map[adapter.Attempt]int)
	for _, miss := range r.ObservedMisses {
		i, ok := indexes[miss.Attempt]
		if !ok {
			i = len(groups)
			indexes[miss.Attempt] = i
			groups = append(groups, AttemptGroup{Attempt: miss.Attempt})
		}
		groups[i].Misses = append(groups[i].Misses, miss)
	}
	return groups
}

package overlap

// Numeric aliases keep paths and test names out of the fixture.
type blockID uint32
type testID uint32
type snapshot map[blockID]bool

type evidence uint8

const (
	unknown evidence = iota
	ambiguous
	attributed
)

type observation struct {
	exit      int
	failures  []testID
	blocks    map[blockID]evidence
	misses    *int // nil without a selection comparison, even on success
	fullSuite bool
}

// observe compares cumulative hit bits. A startup hit masks any repeat hit.
// An inconsistent inventory or a lost hit invalidates the entire comparison.
func observe(start, end snapshot, exit int, failures []testID) observation {
	out := observation{exit: exit, failures: append([]testID(nil), failures...), fullSuite: true}
	if len(start) != len(end) {
		return out
	}
	blocks := make(map[blockID]evidence)
	for id, before := range start {
		after, present := end[id]
		if !present || (before && !after) {
			return out
		}
		switch {
		case before:
			blocks[id] = ambiguous
		case after:
			blocks[id] = attributed
		}
	}
	out.blocks = blocks
	return out
}

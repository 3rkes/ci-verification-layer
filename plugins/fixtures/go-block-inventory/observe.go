package inventory

// Block identifies a coverage region independently of its execution count.
type Block struct {
	File                   string
	StartLine, StartColumn int
	EndLine, EndColumn     int
	Statements             int
}

type Measurement struct {
	Block Block
	Count uint64
}

type Observation struct {
	Verified map[Block]bool
	Complete bool
}

// Observe expects an independently supplied set of instrumented blocks.
// A partial profile can prove hits but cannot establish absence of coverage.
func Observe(expected map[Block]struct{}, profile []Measurement) Observation {
	result := Observation{Verified: make(map[Block]bool)}
	seen := make(map[Block]bool)
	result.Complete = len(expected) > 0 && len(profile) == len(expected)
	for _, row := range profile {
		if _, ok := expected[row.Block]; !ok {
			result.Complete = false
			continue
		}
		if seen[row.Block] {
			result.Complete = false
		}
		seen[row.Block] = true
		if row.Count > 0 {
			result.Verified[row.Block] = true
		}
	}
	return result
}

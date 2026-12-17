// Package blockers reduces synthetic observations using opaque aliases only.
package blockers

type Event struct {
	Package     string
	Test        string // Empty for a package event.
	Action      string
	Output      string
	FailedBuild string // Supplied dependency alias, never inferred from output.
}

type Leaf struct {
	Package, Test string
}

type Result struct {
	Exit            int
	FailedPackages  []string
	BlockedBy       map[string][]string // Dependency alias to affected packages.
	UnknownBuild    []string
	FailedTests     []Leaf
	Unobserved      []Leaf
	SelectionMisses *int // Nil without an independent selection comparison.
}

// Observe keeps package failures independent of individual test outcomes.
// Only a terminal test event accounts for an inventory entry.
func Observe(exit int, inventory []Leaf, events []Event) Result {
	result := Result{Exit: exit, BlockedBy: make(map[string][]string)}
	seen := make(map[Leaf]bool)
	for _, event := range events {
		if event.Test != "" {
			leaf := Leaf{event.Package, event.Test}
			switch event.Action {
			case "fail":
				result.FailedTests = append(result.FailedTests, leaf)
				seen[leaf] = true
			case "pass", "skip":
				seen[leaf] = true
			}
			continue
		}
		if event.Action != "fail" {
			continue
		}
		result.FailedPackages = append(result.FailedPackages, event.Package)
		if dep := event.FailedBuild; dep != "" {
			result.BlockedBy[dep] = append(result.BlockedBy[dep], event.Package)
		} else {
			result.UnknownBuild = append(result.UnknownBuild, event.Package)
		}
	}
	for _, leaf := range inventory {
		if !seen[leaf] {
			result.Unobserved = append(result.Unobserved, leaf)
		}
	}
	return result
}

// Package auditbranch checks synthetic fixtures for branch clues only.
// A clue cannot establish authorship, billing or developer wait time.
package auditbranch

import "regexp"

var syntheticAgentV1 = regexp.MustCompile(`^synthetic-agent/[a-z0-9]+$`)

// Result contains only the matching rule code and its evidence status.
type Result struct {
	RuleCode string
	Status   string
}

// Match treats an empty branch as absent evidence.
func Match(branch string) Result {
	if syntheticAgentV1.MatchString(branch) {
		return Result{RuleCode: "synthetic-agent-v1", Status: "clue-only"}
	}
	return Result{Status: "unknown"}
}

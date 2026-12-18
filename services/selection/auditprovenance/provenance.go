// Package auditprovenance classifies normalized evidence without retaining source data.
package auditprovenance

type signal uint8

const (
	missing signal = iota
	branchClue
	explicitConfirmation
	conflict
)

type result struct {
	Version int    `json:"version"`
	Status  string `json:"status"`
	Reason  string `json:"reason"`
}

// reduce treats conflict as a veto, even when confirmation is present.
// Attribution alone establishes neither actual billing nor developer wait.
func reduce(signals []signal) result {
	const version = 1
	var confirmed, clue bool
	for _, s := range signals {
		switch s {
		case conflict:
			return result{version, "unassigned", "conflict"}
		case explicitConfirmation:
			confirmed = true
		case branchClue:
			clue = true
		}
	}
	switch {
	case confirmed:
		return result{version, "confirmed", "explicit_confirmation"}
	case clue:
		return result{version, "clue_only", "branch_clue"}
	default:
		return result{version, "unknown", "no_evidence"}
	}
}

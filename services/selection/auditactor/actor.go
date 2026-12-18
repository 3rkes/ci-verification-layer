// Package auditactor classifies synthetic author evidence for a CI cost audit.
// Attribution alone establishes neither actual billing nor developer wait.
package auditactor

// AuthorType is a normalized category with no actor identifier.
type AuthorType uint8

const (
	Missing AuthorType = iota
	Bot
	User
)

// Classify confirms only a bot with explicit approved-agent app evidence.
// A missing or unmatched app supplies false.
func Classify(author AuthorType, approvedApp bool) (status, reason string) {
	switch author {
	case Missing:
		return "unknown", "missing_author_type"
	case Bot:
		if approvedApp {
			return "confirmed_agent", "approved_agent_app"
		}
		return "unknown", "no_approved_app"
	case User:
		if approvedApp {
			return "unknown", "conflicting_evidence"
		}
		return "unknown", "non_automation"
	default:
		return "unknown", "unsupported_author_type"
	}
}

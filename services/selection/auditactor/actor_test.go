package auditactor_test

import (
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/auditactor"
)

func TestExplicitAppEvidence(t *testing.T) {
	for _, tc := range []struct {
		name           string
		author         auditactor.AuthorType
		approved       bool
		status, reason string
	}{
		{"matching bot and app", auditactor.Bot, true, "confirmed_agent", "approved_agent_app"},
		{"generic bot or unmatched app", auditactor.Bot, false, "unknown", "no_approved_app"},
		{"no evidence", auditactor.Missing, false, "unknown", "missing_author_type"},
		{"app alone", auditactor.Missing, true, "unknown", "missing_author_type"},
		{"conflicting user and app", auditactor.User, true, "unknown", "conflicting_evidence"},
		{"user alone", auditactor.User, false, "unknown", "non_automation"},
		{"unsupported type with app", 255, true, "unknown", "unsupported_author_type"},
		{"unsupported type alone", 255, false, "unknown", "unsupported_author_type"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status, reason := auditactor.Classify(tc.author, tc.approved)
			if status != tc.status || reason != tc.reason {
				t.Fatalf("got (%q, %q), want (%q, %q)", status, reason, tc.status, tc.reason)
			}
		})
	}
}

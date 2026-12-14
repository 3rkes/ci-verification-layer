package wastesignalreasons

import "testing"

type evidence struct {
	lineage, attempt, reported, tested string
}

func primaryReason(input evidence) string {
	switch {
	case input.lineage != "direct":
		return "unsupported_lineage"
	case input.attempt == "":
		return "missing_attempt"
	case input.reported != input.tested:
		return "inconsistent_revisions"
	default:
		return ""
	}
}

func TestPrimaryReason(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input evidence
		want  string
	}{
		{"valid", evidence{"direct", "try-a", "rev-a", "rev-a"}, ""},
		{"lineage", evidence{"via-fox", "try-a", "rev-a", "rev-a"}, "unsupported_lineage"},
		{"attempt", evidence{"direct", "", "rev-a", "rev-a"}, "missing_attempt"},
		{"revisions", evidence{"direct", "try-a", "rev-a", "rev-b"}, "inconsistent_revisions"},
		{"lineage_attempt", evidence{"via-fox", "", "rev-a", "rev-a"}, "unsupported_lineage"},
		{"lineage_revisions", evidence{"via-owl", "try-b", "rev-b", "rev-c"}, "unsupported_lineage"},
		{"attempt_revisions", evidence{"direct", "", "rev-b", "rev-c"}, "missing_attempt"},
		{"all_three", evidence{"via-owl", "", "rev-b", "rev-c"}, "unsupported_lineage"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := primaryReason(tc.input); got != tc.want {
				t.Errorf("primaryReason() = %q, want %q", got, tc.want)
			}
		})
	}
}

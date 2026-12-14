package wastepublicsubject

import (
	"encoding/json"
	"testing"
)

// The preflight has one approved display label and no production entry point.
const approvedLabel = "paper-moon-fixture/clockwork-puddle"

type subjectFixture struct {
	repositoryID string
	display      string
}

type publicSubject struct {
	Label string `json:"label"`
}

func (s publicSubject) text() []byte {
	return []byte("Repository: " + s.Label + "\n")
}

func preflight(expectedID string, subject subjectFixture) publicSubject {
	if expectedID != "" && subject.repositoryID == expectedID && subject.display == approvedLabel {
		return publicSubject{Label: approvedLabel}
	}
	return publicSubject{Label: "unavailable"}
}

func TestPublicSubjectPreflight(t *testing.T) {
	const expectedID = "fixture-id-001"
	tests := []struct {
		name     string
		expected string
		subject  subjectFixture
		want     string
	}{
		{"verified", expectedID, subjectFixture{"fixture-id-001", approvedLabel}, approvedLabel},
		{"colliding_alias", expectedID, subjectFixture{"fixture-id-002", approvedLabel}, "unavailable"},
		{"matching_id_unbound_slug", expectedID, subjectFixture{expectedID, "paper-moon-fixture/copper-comet"}, "unavailable"},
		{"wrong_expected_id", "fixture-id-002", subjectFixture{"fixture-id-001", approvedLabel}, "unavailable"},
		{"missing_id", expectedID, subjectFixture{"", approvedLabel}, "unavailable"},
		{"missing_expected_id", "", subjectFixture{"fixture-id-001", approvedLabel}, "unavailable"},
		{"both_ids_absent", "", subjectFixture{"", approvedLabel}, "unavailable"},
		{"id_case_difference", expectedID, subjectFixture{"Fixture-id-001", approvedLabel}, "unavailable"},
		{"id_whitespace", expectedID, subjectFixture{"fixture-id-001 ", approvedLabel}, "unavailable"},
		{"unapproved_display", expectedID, subjectFixture{expectedID, "unbound"}, "unavailable"},
		{"url", expectedID, subjectFixture{expectedID, "https://example.invalid/" + approvedLabel}, "unavailable"},
		{"whitespace", expectedID, subjectFixture{expectedID, " " + approvedLabel}, "unavailable"},
		{"control", expectedID, subjectFixture{expectedID, approvedLabel + "\n\x00"}, "unavailable"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			report := preflight(tc.expected, tc.subject)
			t.Run("text", func(t *testing.T) {
				if string(report.text()) != "Repository: "+tc.want+"\n" {
					t.Fatal("unexpected label in text output")
				}
			})
			t.Run("json", func(t *testing.T) {
				data, err := json.Marshal(report)
				if err != nil {
					t.Fatal(err)
				}
				if string(data) != `{"label":"`+tc.want+`"}` {
					t.Fatal("unexpected JSON output")
				}
			})
		})
	}
}

package descriptorfixture

import (
	"os/exec"
	"testing"
)

func TestPythonDescriptorFixtures(t *testing.T) {
	methods := []string{
		"test_exact_report_is_candidate_metadata_only",
		"test_each_binding_is_independently_required",
		"test_missing_unknown_or_malformed_metadata_fails_closed",
		"test_unknown_expected_identity_cannot_corroborate_unknown_metadata",
		"test_ambiguous_candidates_in_either_order",
		"test_absent_report_and_unapproved_names",
		"test_descriptor_count_boundary",
		"test_repository_length_boundary",
		"test_report_name_length_boundary",
		"test_numeric_boundaries",
	}
	for _, method := range methods {
		t.Run(method, func(t *testing.T) {
			testID := "test_descriptor.DescriptorTests." + method
			cmd := exec.Command("python3", "-B", "-m", "unittest", "-v", testID)
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("%s failed: %v\n%s", testID, err, output)
			}
			t.Logf("%s", output)
		})
	}
}

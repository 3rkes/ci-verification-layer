package action

import (
	"os/exec"
	"testing"
)

func TestOfflineActionFixture(t *testing.T) {
	for _, name := range []string{
		"test_merge_binding_and_exit_parity",
		"test_exact_pr_control_and_late_foreign_report",
		"test_conflicting_delivery_preserves_observed_failure",
		"test_error_missing_and_deadline",
	} {
		t.Run(name, func(t *testing.T) {
			cmd := exec.Command("python3", "-I", "test_entry.py", "ActionTest."+name)
			if output, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("offline Action fixture failed: %v\n%s", err, output)
			}
		})
	}
}

func TestOfflineCLIHandoff(t *testing.T) {
	cmd := exec.Command("python3", "-I", "test_cli_fixture.py", "CLIActionTest.test_cli_handoff")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("offline CLI handoff failed: %v\n%s", err, output)
	}
}

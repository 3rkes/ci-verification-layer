package wastehistorypresence_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const fixture = "dashboard/testdata/waste-report/cases.json"
const renderer = "services/wastereport/selfserveoutput"

func TestHistoryPresence(t *testing.T) {
	t.Setenv("GOWORK", "off")
	t.Setenv("GOTOOLCHAIN", "local")
	t.Setenv("GOPROXY", "off")
	bin := filepath.Join(t.TempDir(), "selfserveoutput")
	build := exec.Command("go", "build", "-buildvcs=false", "-o", bin, ".")
	build.Dir = filepath.Join("../..", renderer)
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build renderer: %v\n%s", err, out)
	}

	original, err := os.ReadFile(filepath.Join("../..", fixture))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, changes, state, textNumber, jsonNumber string
	}{
		{"null", "null", "unavailable", "unknown", "null"},
		{"absent", "", "unavailable", "unknown", "null"},
		{"empty", "[]", "complete", "0", "0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := mirror(t, original, tc.changes)
			render := func(t *testing.T, format string) []byte {
				t.Helper()
				cmd := exec.Command(bin, "--case", "complete", "--include-model", "--format", format)
				cmd.Dir = dir
				out, err := cmd.Output()
				if err != nil {
					if e, ok := err.(*exec.ExitError); ok {
						t.Fatalf("render: %v: %s", err, e.Stderr)
					}
					t.Fatal(err)
				}
				return out
			}
			t.Run("text", func(t *testing.T) {
				fields := map[string]string{}
				for _, line := range strings.Split(string(render(t, "text")), "\n") {
					key, value, ok := strings.Cut(line, ": ")
					if !ok {
						continue
					}
					if _, exists := fields[key]; exists {
						t.Errorf("duplicate %q", key)
					}
					fields[key] = value
				}
				want := map[string]string{
					"History completeness":     tc.state,
					"Rate coverage":            tc.state,
					"Observed job minutes":     tc.textNumber,
					"Priced job minutes":       tc.textNumber,
					"Modeled cost (USD cents)": tc.textNumber,
				}
				if tc.state == "unavailable" {
					want["Coverage reason"] = "missing_history"
				} else if reason, ok := fields["Coverage reason"]; ok {
					t.Errorf("unexpected coverage reason %q", reason)
				}
				for key, value := range want {
					if got, ok := fields[key]; !ok {
						t.Errorf("missing %q", key)
					} else if got != value {
						t.Errorf("%s = %q, want %q", key, got, value)
					}
				}
			})
			t.Run("json", func(t *testing.T) {
				var report, model map[string]json.RawMessage
				if err := json.Unmarshal(render(t, "json"), &report); err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal(report["model_estimate"], &model); err != nil {
					t.Fatalf("model_estimate: %v", err)
				}
				// RawMessage keeps explicit null distinct from a missing key.
				check := func(obj map[string]json.RawMessage, key, want string) {
					t.Helper()
					if got, ok := obj[key]; !ok {
						t.Errorf("missing %q", key)
					} else if string(got) != want {
						t.Errorf("%s = %s, want %s", key, got, want)
					}
				}
				reason := "null"
				if tc.state == "unavailable" {
					reason = `"missing_history"`
				}
				state := `"` + tc.state + `"`
				check(report, "history_completeness", state)
				check(report, "coverage_reason", reason)
				check(report, "observed_job_minutes", tc.jsonNumber)
				check(model, "coverage", state)
				check(model, "priced_job_minutes", tc.jsonNumber)
				check(model, "cost_cents", tc.jsonNumber)
			})
		})
	}
}

func mirror(t *testing.T, original []byte, changes string) string {
	t.Helper()
	// Preserve all cases and the original expected values as decoys.
	var cases map[string]map[string]json.RawMessage
	if err := json.Unmarshal(original, &cases); err != nil {
		t.Fatal(err)
	}
	complete := cases["complete"]
	if _, ok := complete["changes"]; !ok {
		t.Fatal("missing complete.changes in stock fixture")
	}
	if changes == "" {
		delete(complete, "changes")
	} else {
		complete["changes"] = json.RawMessage(changes)
	}
	data, err := json.Marshal(cases)
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	path := filepath.Join(root, fixture)
	dir := filepath.Join(root, renderer)
	for _, p := range []string{filepath.Dir(path), dir} {
		if err := os.MkdirAll(p, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return dir
}

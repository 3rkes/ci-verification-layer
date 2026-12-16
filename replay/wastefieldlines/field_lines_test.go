package wastefieldlines

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	commandDir = "services/wastereport/selfserveoutput"
	fixture    = "api/history/created-window-gap.json"
	label      = "Observed job minutes:"
)

func observedLines(report []byte) []string {
	var values []string
	for _, line := range strings.Split(string(report), "\n") {
		if value, ok := strings.CutPrefix(strings.TrimSpace(line), label); ok {
			values = append(values, strings.TrimSpace(value))
		}
	}
	return values
}

func singleUnknown(values []string) bool {
	return len(values) == 1 && values[0] == "unknown"
}

func nullObserved(report []byte) bool {
	if !json.Valid(report) {
		return false
	}
	// Read top-level keys in order. A map would overwrite earlier values.
	dec := json.NewDecoder(bytes.NewReader(report))
	if start, err := dec.Token(); err != nil || start != json.Delim('{') {
		return false
	}
	found := false
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return false
		}
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return false
		}
		if key == "observed_job_minutes" {
			if found || string(value) != "null" {
				return false
			}
			found = true
		}
	}
	return found
}

func TestRejectDuplicateObservedMinutes(t *testing.T) {
	for name, report := range map[string]string{
		"number_first": `{"observed_job_minutes":17,"observed_job_minutes":null}`,
		"number_last":  `{"observed_job_minutes":null,"observed_job_minutes":17}`,
		"both_null":    `{"observed_job_minutes":null,"observed_job_minutes":null}`,
	} {
		t.Run(name, func(t *testing.T) {
			if !json.Valid([]byte(report)) {
				t.Fatal("invalid test input")
			}
			if nullObserved([]byte(report)) {
				t.Errorf("accepted duplicate observed minutes in %s", report)
			}
		})
	}
}

func TestObservedFieldChecks(t *testing.T) {
	for _, report := range []string{
		label + " 17\n" + label + " unknown",
		label + " unknown\n" + label + " 17",
		label + " unknown\n" + label + " unknown",
		"",
	} {
		if singleUnknown(observedLines([]byte(report))) {
			t.Errorf("accepted invalid text %q", report)
		}
	}

	var fields map[string]json.RawMessage
	report := []byte(`{"coverage_reason":"truncated\nObserved job minutes: 17","observed_job_minutes":null}`)
	if !nullObserved(report) {
		t.Fatal("field-like string obscured the null field")
	}
	if err := json.Unmarshal(report, &fields); err != nil {
		t.Fatal(err)
	}
	fields["observed_job_minutes"] = json.RawMessage("17")
	for _, variant := range []string{"numeric", "missing"} {
		data, err := json.Marshal(fields)
		if err != nil {
			t.Fatal(err)
		}
		if nullObserved(data) {
			t.Errorf("accepted %s field in %s", variant, data)
		}
		delete(fields, "observed_job_minutes")
	}
}

func runReport(t *testing.T, bin, format string, data []byte, allowRefusal bool) ([]byte, bool) {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, commandDir)
	path := filepath.Join(root, fixture)
	for _, d := range []string{dir, filepath.Dir(path)} {
		if err := os.MkdirAll(d, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, "-case", "created_window_gap", "-format", format)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		if e, ok := err.(*exec.ExitError); ok && allowRefusal && e.ExitCode() > 0 && len(out) == 0 {
			t.Log("clean refusal", e)
			return nil, false
		}
		t.Fatalf("report failed: %v, stdout %q", err, out)
	}
	return out, true
}

func TestCreatedWindowGapFieldLines(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "report")
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Dir = filepath.Join("../..", commandDir)
	build.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "GOPROXY=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	control, err := os.ReadFile(filepath.Join("../..", fixture))
	if err != nil {
		t.Fatal(err)
	}
	var gap struct{ Expected struct{ Reason string } }
	if err := json.Unmarshal(control, &gap); err != nil {
		t.Fatal(err)
	}
	before, _ := json.Marshal(gap.Expected.Reason)
	after, _ := json.Marshal(gap.Expected.Reason + "\nObserved job minutes: 17")
	if gap.Expected.Reason == "" || bytes.Count(control, before) != 1 {
		t.Fatal("expected a unique nonempty fixture reason")
	}
	changed := bytes.Replace(control, before, after, 1)

	t.Run("text", func(t *testing.T) {
		out, _ := runReport(t, bin, "text", control, false)
		if values := observedLines(out); !singleUnknown(values) {
			t.Fatalf("control observed lines: %q", values)
		}
		out, emitted := runReport(t, bin, "text", changed, true)
		if !emitted {
			return
		}
		values := observedLines(out)
		if singleUnknown(values) {
			return
		}
		// Only the known pair is diagnostic. Escaping the reason or
		// refusing it also passes, without depending on JSON behavior.
		slices.Sort(values)
		if !slices.Equal(values, []string{"17", "unknown"}) {
			t.Fatalf("unexpected observed lines: %q", values)
		}
		t.Log("rejected ambiguous native text: coverage reason adds 17 alongside unknown")
	})
	t.Run("json", func(t *testing.T) {
		out, _ := runReport(t, bin, "json", control, false)
		if !nullObserved(out) {
			t.Fatalf("control requires explicit null: %s", out)
		}
		out, emitted := runReport(t, bin, "json", changed, true)
		if emitted && !nullObserved(out) {
			t.Fatalf("changed reason requires explicit null: %s", out)
		}
	})
}

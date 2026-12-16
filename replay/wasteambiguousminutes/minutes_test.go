package wasteambiguousminutes_test

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"testing"
)

// Keep every matching member in source order. Decoding a row into a
// struct or map first would lose the very conflict this replay checks.
func members(t *testing.T, raw []byte, name string) []json.RawMessage {
	t.Helper()
	d := json.NewDecoder(bytes.NewReader(raw))
	if tok, err := d.Token(); err != nil || tok != json.Delim('{') {
		t.Fatalf("expected object, got %v (%v)", tok, err)
	}
	var values []json.RawMessage
	for d.More() {
		key, err := d.Token()
		if err != nil {
			t.Fatal(err)
		}
		var value json.RawMessage
		if err := d.Decode(&value); err != nil {
			t.Fatal(err)
		}
		if key == name {
			values = append(values, value)
		}
	}
	if _, err := d.Token(); err != nil {
		t.Fatal(err)
	}
	return values
}

func inspect(t *testing.T, raw []byte) ([][]int, int, bool) {
	t.Helper()
	complete := members(t, raw, "complete")
	if len(complete) != 1 {
		t.Fatal("expected one complete case")
	}
	changes := members(t, complete[0], "changes")
	if len(changes) != 1 {
		t.Fatal("expected one changes array")
	}
	var rows []json.RawMessage
	if err := json.Unmarshal(changes[0], &rows); err != nil {
		t.Fatal(err)
	}
	fields := make([][]int, len(rows))
	total := 0
	unique := true
	for i, row := range rows {
		for _, v := range members(t, row, "ci_minutes") {
			n, err := strconv.Atoi(string(v))
			if err != nil {
				t.Fatal(err)
			}
			fields[i] = append(fields[i], n)
		}
		if len(fields[i]) != 1 {
			unique = false
			continue
		}
		total += fields[i][0]
	}
	return fields, total, unique
}

func reportedMinutes(t *testing.T, format string, out []byte) int {
	t.Helper()
	if format == "json" {
		var report struct {
			Minutes *int `json:"observed_job_minutes"`
		}
		if err := json.Unmarshal(out, &report); err != nil || report.Minutes == nil {
			t.Fatalf("missing JSON minutes: %s (%v)", out, err)
		}
		return *report.Minutes
	}
	matches := regexp.MustCompile(`(?m)^Observed job minutes: ([0-9]+)$`).FindAllSubmatch(out, -1)
	if len(matches) != 1 {
		t.Fatalf("expected one text total: %s", out)
	}
	n, err := strconv.Atoi(string(matches[0][1]))
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func TestAmbiguousMinutes(t *testing.T) {
	const command = "services/wastereport/selfserveoutput"
	const fixture = "dashboard/testdata/waste-report/cases.json"
	source, err := os.ReadFile(filepath.Join("../..", fixture))
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(t.TempDir(), "selfserveoutput")
	build := exec.Command("go", "build", "-o", binary, ".")
	build.Dir = filepath.Join("../..", command)
	build.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "GOPROXY=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v: %s", err, out)
	}

	const original = `"ci_minutes": 40`
	for _, tc := range []struct {
		name, replacement string
		first             []int
		ambiguous         bool
	}{
		{"control", original, []int{40}, false},
		{"40_then_60", original + `, "ci_minutes": 60`, []int{40, 60}, true},
		{"60_then_40", `"ci_minutes": 60, ` + original, []int{60, 40}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := bytes.Replace(source, []byte(original), []byte(tc.replacement), 1)
			fields, total, unique := inspect(t, raw)
			if !reflect.DeepEqual(fields, [][]int{tc.first, {10}}) {
				t.Fatalf("unexpected row members: %v", fields)
			}
			if unique == tc.ambiguous || (unique && total != 50) {
				t.Fatalf("unexpected evidence: unique=%v total=%d", unique, total)
			}
			for _, format := range []string{"text", "json"} {
				t.Run(format, func(t *testing.T) {
					root := t.TempDir()
					path := filepath.Join(root, fixture)
					cmd := exec.Command(binary, "-case", "complete", "-format", format)
					cmd.Dir = filepath.Join(root, command)
					for _, dir := range []string{cmd.Dir, filepath.Dir(path)} {
						if err := os.MkdirAll(dir, 0700); err != nil {
							t.Fatal(err)
						}
					}
					if err := os.WriteFile(path, raw, 0600); err != nil {
						t.Fatal(err)
					}
					out, err := cmd.Output()
					if err != nil {
						if exit, ok := err.(*exec.ExitError); ok && exit.ExitCode() > 0 && len(out) == 0 && tc.ambiguous {
							t.Log("clean refusal")
							return
						}
						t.Fatalf("unexpected command failure: %v stdout=%q", err, out)
					}
					got := reportedMinutes(t, format, out)
					// A plausible total (even the control's 50) cannot resolve two
					// conflicting values in one row. Neither format is an oracle for the other.
					supported := unique && got == total
					if supported == tc.ambiguous {
						t.Fatalf("reported %d for %v, supported=%v", got, fields, supported)
					}
					if !supported {
						t.Logf("gap: command reported %d minutes despite conflicting row %v; report disqualified", got, fields[0])
					} else {
						t.Logf("verified %d minutes", got)
					}
				})
			}
		})
	}
}

package wastepriceallocation_test

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const module = "services/wastereport/selfserveoutput"
const fixture = "dashboard/testdata/waste-report/cases.json"

func TestSyntheticPriceAllocation(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "report")
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Dir = filepath.Join("../..", module)
	build.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "GOPROXY=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	original, err := os.ReadFile(filepath.Join("../..", fixture))
	if err != nil {
		t.Fatal(err)
	}
	moved := reallocate(t, original, false)
	reversed := reallocate(t, original, true)
	for _, view := range []struct {
		format string
		check  func([]byte, int) error
	}{{"text", checkText}, {"json", checkJSON}} {
		t.Run(view.format, func(t *testing.T) {

			for _, tc := range []struct {
				name  string
				input []byte
				cents int
			}{
				{"baseline", original, 40*2 + 10*4},
				{"moved", moved, 30*2 + 20*4},
				{"reversed", reversed, 30*2 + 20*4},
			} {
				t.Run(tc.name, func(t *testing.T) {
					out := runReport(t, bin, view.format, tc.input)
					if err := view.check(out, tc.cents); err != nil {
						t.Fatalf("%v\n%s", err, out)
					}
					if tc.name == "baseline" {
						t.Run("reject_stale_120", func(t *testing.T) {
							if view.check(out, 140) == nil {
								t.Fatal("accepted stale 120-cent report after reallocation")
							}
						})
					}
				})
			}
		})
	}
}

func runReport(t *testing.T, bin, format string, input []byte) []byte {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, fixture)
	cwd := filepath.Join(dir, module)
	for _, d := range []string{cwd, filepath.Dir(path)} {
		if err := os.MkdirAll(d, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(path, input, 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bin, "--case", "complete", "--format", format, "--include-model")
	cmd.Dir = cwd
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// Preserve all unrelated fields, including the deliberately stale expected block.
func reallocate(t *testing.T, original []byte, reverse bool) []byte {
	t.Helper()
	var cases map[string]map[string]json.RawMessage
	if err := json.Unmarshal(original, &cases); err != nil {
		t.Fatal(err)
	}
	var rows []map[string]json.RawMessage
	if err := json.Unmarshal(cases["complete"]["changes"], &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("want two complete rows, got %d", len(rows))
	}
	for _, row := range rows {
		switch {
		case string(row["rate_cents"]) == "2" && string(row["ci_minutes"]) == "40":
			row["ci_minutes"] = json.RawMessage("30")
		case string(row["rate_cents"]) == "4" && string(row["ci_minutes"]) == "10":
			row["ci_minutes"] = json.RawMessage("20")
		default:
			t.Fatal("unexpected complete fixture allocation")
		}
	}
	if reverse {
		rows[0], rows[1] = rows[1], rows[0]
	}
	changes, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	cases["complete"]["changes"] = changes
	data, err := json.Marshal(cases)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func checkText(out []byte, cents int) error {
	lines := strings.Split(string(out), "\n")
	for label, want := range map[string]string{
		"Observed job minutes": "Observed job minutes: 50",
		"Rate coverage":        "Rate coverage: complete",
		"Priced job minutes":   "Priced job minutes: 50",
		"Modeled cost":         fmt.Sprintf("Modeled cost (USD cents): %d", cents),
	} {
		matches := 0
		for _, line := range lines {
			if strings.HasPrefix(line, label) {
				matches++
				if line != want {
					return fmt.Errorf("want %q, got %q", want, line)
				}
			}
		}
		if matches != 1 {
			return fmt.Errorf("got %d lines for %s", matches, label)
		}
	}
	return nil
}

func checkJSON(out []byte, cents int) error {
	var report struct {
		Observed int `json:"observed_job_minutes"`
		Model    struct {
			Coverage string `json:"coverage"`
			Priced   int    `json:"priced_job_minutes"`
			Cost     int    `json:"cost_cents"`
			Currency string `json:"currency"`
		} `json:"model_estimate"`
	}
	if err := json.Unmarshal(out, &report); err != nil {
		return err
	}
	m := report.Model
	if report.Observed != 50 || m.Coverage != "complete" || m.Priced != 50 || m.Cost != cents || m.Currency != "USD" {
		return fmt.Errorf("want complete coverage, 50 observed and priced minutes and %d USD cents, got %+v", cents, report)
	}
	return nil
}

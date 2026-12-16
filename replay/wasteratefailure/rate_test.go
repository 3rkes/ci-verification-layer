package wasteratefailure

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const (
	service = "services/wastereport/selfserveoutput"
	fixture = "dashboard/testdata/waste-report/cases.json"
)

func TestInvalidSecondRate(t *testing.T) {
	control, err := os.ReadFile(filepath.Join("../..", fixture))
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Complete struct {
			Changes []struct {
				Minutes *int `json:"ci_minutes"`
				Rate    *int `json:"rate_cents"`
			}
		}
	}
	if err := json.Unmarshal(control, &source); err != nil {
		t.Fatal(err)
	}
	minutes, cents := 0, 0
	for _, row := range source.Complete.Changes {
		if row.Minutes == nil || *row.Minutes < 0 || row.Rate == nil || *row.Rate < 0 {
			t.Fatal("invalid complete control")
		}
		minutes += *row.Minutes
		cents += *row.Minutes * *row.Rate
	}
	if len(source.Complete.Changes) != 2 || minutes != 50 || cents != 120 {
		t.Fatalf("unexpected control: %d minutes, %d cents", minutes, cents)
	}

	// Keep every other case and every other change field intact.
	var cases map[string]map[string]json.RawMessage
	if err := json.Unmarshal(control, &cases); err != nil {
		t.Fatal(err)
	}
	var changes []map[string]json.RawMessage
	if err := json.Unmarshal(cases["complete"]["changes"], &changes); err != nil {
		t.Fatal(err)
	}

	bin := filepath.Join(t.TempDir(), "report")
	build := exec.Command("go", "build", "-buildvcs=false", "-o", bin, ".")
	build.Dir = filepath.Join("../..", service)
	build.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "GOPROXY=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	for _, rate := range []struct{ name, value string }{{"negative", "-1"}, {"fraction", "1.5"}, {"string", `"4"`}} {
		changes[1]["rate_cents"] = json.RawMessage(rate.value)
		rows, err := json.Marshal(changes)
		if err != nil {
			t.Fatal(err)
		}
		cases["complete"]["changes"] = rows
		invalid, err := json.Marshal(cases)
		if err != nil {
			t.Fatal(err)
		}
		for _, format := range []string{"text", "json"} {
			for _, model := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%s/model=%t", rate.name, format, model), func(t *testing.T) {
					root := t.TempDir()
					dir, file := filepath.Join(root, service), filepath.Join(root, fixture)
					for _, path := range []string{dir, filepath.Dir(file)} {
						if err := os.MkdirAll(path, 0700); err != nil {
							t.Fatal(err)
						}
					}
					args := []string{"-case", "complete", "-format", format}
					if model {
						args = append(args, "-include-model")
					}
					run := func(data []byte) ([]byte, error) {
						if err := os.WriteFile(file, data, 0600); err != nil {
							t.Fatal(err)
						}
						cmd := exec.Command(bin, args...)
						cmd.Dir = dir
						return cmd.Output()
					}
					out, err := run(invalid)
					if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() <= 0 || len(out) != 0 {
						t.Errorf("expected refusal with empty stdout, got %v, %q", err, out)
					}
					out, err = run(control)
					if err != nil {
						t.Fatalf("restored control: %v", err)
					}
					if format == "text" {
						checkText(t, string(out), model, minutes, cents)
					} else {
						checkJSON(t, out, model, minutes, cents)
					}
				})
			}
		}
	}
}

func checkText(t *testing.T, out string, model bool, minutes, cents int) {
	t.Helper()
	fields := map[string]string{}
	for _, line := range strings.Split(out, "\n") {
		key, value, ok := strings.Cut(line, ": ")
		if !ok {
			continue
		}
		if _, exists := fields[key]; exists {
			t.Fatalf("duplicate field %q", key)
		}
		fields[key] = value
	}
	if fields["Observed job minutes"] != strconv.Itoa(minutes) {
		t.Errorf("wrong minutes: %s", out)
	}
	for _, key := range []string{"Actual billing", "Waste attribution", "Realized savings", "Selector savings"} {
		if fields[key] != "unknown" {
			t.Errorf("%s must be unknown: %s", key, out)
		}
	}
	for key, want := range map[string]string{
		"Model estimate":           "Synthetic per-change rates (fixture v1)",
		"Rate coverage":            "complete",
		"Priced job minutes":       strconv.Itoa(minutes),
		"Modeled cost (USD cents)": strconv.Itoa(cents),
	} {
		got, present := fields[key]
		if present != model || (model && got != want) {
			t.Errorf("unexpected %s: %s", key, out)
		}
	}
}

func checkJSON(t *testing.T, out []byte, model bool, minutes, cents int) {
	t.Helper()
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(out, &fields); err != nil {
		t.Fatal(err)
	}
	if string(fields["observed_job_minutes"]) != strconv.Itoa(minutes) {
		t.Errorf("wrong minutes: %s", out)
	}
	for _, key := range []string{"actual_billing", "waste_attribution", "realized_savings", "selector_savings"} {
		if string(fields[key]) != "null" {
			t.Errorf("%s must be explicitly null: %s", key, out)
		}
	}
	raw, present := fields["model_estimate"]
	if present != model {
		t.Fatalf("unexpected model presence: %s", out)
	}
	if model {
		var estimate map[string]json.RawMessage
		if err := json.Unmarshal(raw, &estimate); err != nil {
			t.Fatal(err)
		}
		for key, want := range map[string]string{"currency": `"USD"`, "coverage": `"complete"`, "priced_job_minutes": strconv.Itoa(minutes), "cost_cents": strconv.Itoa(cents)} {
			if string(estimate[key]) != want {
				t.Errorf("wrong %s: %s", key, raw)
			}
		}
	}
}

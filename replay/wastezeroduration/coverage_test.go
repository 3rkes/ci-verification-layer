package wastezeroduration

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	fixture = "dashboard/testdata/waste-report/cases.json"
	cli     = "services/wastereport/selfserveoutput"
)

type change struct {
	Author    string         `json:"author"`
	Minutes   int            `json:"ci_minutes"`
	Rate      *int           `json:"rate_cents"`
	Unrelated int            `json:"unrelated_minutes"`
	Retries   map[string]int `json:"flaky_retries"`
}

type estimate struct {
	observed, priced, cents int
	coverage                string
}

func expected(rows []change) estimate {
	var e estimate
	rates := 0
	for _, row := range rows {
		e.observed += row.Minutes
		if row.Rate != nil {
			rates++
			e.priced += row.Minutes
			e.cents += row.Minutes * *row.Rate
		}
	}
	e.coverage = "partial"
	if rates == len(rows) {
		e.coverage = "complete"
	}
	return e
}

func checkText(data []byte, w estimate) error {
	fields := map[string]string{}
	for _, line := range strings.Split(string(data), "\n") {
		key, value, ok := strings.Cut(line, ": ")
		if !ok {
			continue
		}
		if _, exists := fields[key]; exists {
			return fmt.Errorf("duplicate %s", key)
		}
		fields[key] = value
	}
	for key, want := range map[string]string{
		"Observed job minutes": fmt.Sprint(w.observed), "Priced job minutes": fmt.Sprint(w.priced),
		"Modeled cost (USD cents)": fmt.Sprint(w.cents), "Rate coverage": w.coverage,
		"Actual billing": "unknown", "Waste attribution": "unknown", "Realized savings": "unknown", "Selector savings": "unknown",
	} {
		if fields[key] != want {
			return fmt.Errorf("%s = %q, want %q", key, fields[key], want)
		}
	}
	return nil
}

func checkJSON(data []byte, w estimate) error {
	var report, model map[string]json.RawMessage
	if err := json.Unmarshal(data, &report); err != nil {
		return err
	}
	if err := json.Unmarshal(report["model_estimate"], &model); err != nil {
		return err
	}
	for _, key := range []string{"actual_billing", "waste_attribution", "realized_savings", "selector_savings"} {
		if string(report[key]) != "null" {
			return fmt.Errorf("%s must be explicitly null", key)
		}
	}
	if string(report["observed_job_minutes"]) != fmt.Sprint(w.observed) {
		return fmt.Errorf("expected %d observed minutes", w.observed)
	}
	for key, want := range map[string]string{
		"priced_job_minutes": fmt.Sprint(w.priced), "cost_cents": fmt.Sprint(w.cents),
		"currency": `"USD"`, "coverage": fmt.Sprintf("%q", w.coverage),
	} {
		if string(model[key]) != want {
			return fmt.Errorf("%s = %s, want %s", key, model[key], want)
		}
	}
	return nil
}

func TestZeroMinuteRateCoverage(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("../..", fixture))
	if err != nil {
		t.Fatal(err)
	}
	var cases map[string]map[string]json.RawMessage
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	var rows []change
	if err := json.Unmarshal(cases["complete"]["changes"], &rows); err != nil {
		t.Fatal(err)
	}
	rows = append(rows, change{Author: "human", Retries: map[string]int{}})

	bin := filepath.Join(t.TempDir(), "selfserveoutput")
	build := exec.Command("go", "build", "-buildvcs=false", "-o", bin, ".")
	build.Dir = filepath.Join("../..", cli)
	build.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "GOPROXY=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	rate := 3
	for _, tc := range []struct {
		name, coverage string
		rate           *int
	}{
		{"null", "partial", nil}, {"valid", "complete", &rate},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows[len(rows)-1].Rate = tc.rate
			want := expected(rows)
			if want != (estimate{50, 50, 120, tc.coverage}) {
				t.Fatalf("unexpected source totals or coverage: %+v", want)
			}
			changes, err := json.Marshal(rows)
			if err != nil {
				t.Fatal(err)
			}
			cases["complete"]["changes"] = changes
			private, err := json.Marshal(cases)
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			dir := filepath.Join(root, cli)
			path := filepath.Join(root, fixture)
			for _, d := range []string{dir, filepath.Dir(path)} {
				if err := os.MkdirAll(d, 0700); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(path, private, 0600); err != nil {
				t.Fatal(err)
			}
			for format, check := range map[string]func([]byte, estimate) error{"text": checkText, "json": checkJSON} {
				t.Run(format, func(t *testing.T) {
					cmd := exec.Command(bin, "-case", "complete", "-include-model", "-format", format)
					cmd.Dir = dir
					out, err := cmd.CombinedOutput()
					if err != nil {
						t.Fatalf("%v: %s", err, out)
					}
					if err := check(out, want); err != nil {
						t.Fatalf("%v\n%s", err, out)
					}
					// With identical totals, the valid-rate output also serves as a
					// fabricated complete claim for the unpriced row.
					if tc.rate != nil {
						partial := want
						partial.coverage = "partial"
						if check(out, partial) == nil {
							t.Fatal("accepted complete coverage for an unpriced zero-minute change")
						}
					}
				})
			}
		})
	}
}

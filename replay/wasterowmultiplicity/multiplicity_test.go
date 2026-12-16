package wasterowmultiplicity

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const (
	cliDir  = "services/wastereport/selfserveoutput"
	fixture = "dashboard/testdata/waste-report/cases.json"
)

type totals struct{ observed, priced, cents int }

// Only the synthetic complete case has this contract. No provider identity is inferred.
func TestRepeatedChange(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("../..", fixture))
	if err != nil {
		t.Fatal(err)
	}
	var cases map[string]map[string]json.RawMessage
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	var rows []json.RawMessage
	if err := json.Unmarshal(cases["complete"]["changes"], &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("want two source changes, got %d", len(rows))
	}
	var minutes, costs [2]int
	for i, raw := range rows {
		var row struct {
			Minutes int `json:"ci_minutes"`
			Rate    int `json:"rate_cents"`
		}
		if err := json.Unmarshal(raw, &row); err != nil {
			t.Fatal(err)
		}
		if row.Minutes != [2]int{40, 10}[i] || row.Rate <= 0 {
			t.Fatalf("unexpected source row %d: %s", i, raw)
		}
		minutes[i], costs[i] = row.Minutes, row.Minutes*row.Rate
	}
	// Weight the source rows directly, independently of the generated array.
	duration := 2*minutes[0] + minutes[1]
	want := totals{duration, duration, 2*costs[0] + costs[1]}
	if want != (totals{90, 90, 200}) {
		t.Fatalf("fixture changed: %+v", want)
	}

	binary := filepath.Join(t.TempDir(), "selfserveoutput")
	build := exec.Command("go", "build", "-buildvcs=false", "-o", binary, ".")
	build.Dir = filepath.Join("../..", cliDir)
	build.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "GOPROXY=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	for _, order := range []struct {
		name    string
		changes []json.RawMessage
	}{
		{"appended", append(rows, rows[0])},
		{"tenFirst", []json.RawMessage{rows[1], rows[0], rows[0]}},
	} {
		t.Run(order.name, func(t *testing.T) {
			root := t.TempDir()
			dir := filepath.Join(root, cliDir)
			path := filepath.Join(root, fixture)
			for _, d := range []string{dir, filepath.Dir(path)} {
				if err := os.MkdirAll(d, 0700); err != nil {
					t.Fatal(err)
				}
			}
			changes, err := json.Marshal(order.changes)
			if err != nil {
				t.Fatal(err)
			}
			cases["complete"]["changes"] = changes
			input, err := json.Marshal(cases)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, input, 0600); err != nil {
				t.Fatal(err)
			}
			for _, format := range []string{"text", "json"} {
				t.Run(format, func(t *testing.T) {
					cmd := exec.Command(binary, "-case", "complete", "-include-model", "-format", format)
					cmd.Dir = dir
					out, err := cmd.Output()
					if err != nil {
						t.Fatal(err)
					}
					if err := checkAccounting(format, out, want); err != nil {
						t.Fatalf("%v\n%s", err, out)
					}
				})
			}
		})
	}
}

var errTotals = errors.New("incorrect totals")

func checkAccounting(format string, out []byte, want totals) error {
	got, err := accounting(format, out)
	if err != nil {
		return err
	}
	if got != want {
		return fmt.Errorf("%w: got %+v, want %+v", errTotals, got, want)
	}
	return nil
}

func accounting(format string, out []byte) (totals, error) {
	if format == "json" {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(out, &fields); err != nil {
			return totals{}, err
		}
		for _, key := range []string{"actual_billing", "waste_attribution", "realized_savings", "selector_savings"} {
			if string(fields[key]) != "null" {
				return totals{}, fmt.Errorf("%s must be present and null", key)
			}
		}
		var report struct {
			Observed int `json:"observed_job_minutes"`
			Model    struct {
				Currency string `json:"currency"`
				Coverage string `json:"coverage"`
				Priced   int    `json:"priced_job_minutes"`
				Cost     int    `json:"cost_cents"`
			} `json:"model_estimate"`
		}
		if err := json.Unmarshal(out, &report); err != nil {
			return totals{}, err
		}
		if report.Model.Currency != "USD" || report.Model.Coverage != "complete" {
			return totals{}, fmt.Errorf("want complete USD estimate")
		}
		return totals{report.Observed, report.Model.Priced, report.Model.Cost}, nil
	}
	fields := map[string]string{}
	for _, line := range strings.Split(string(out), "\n") {
		key, value, ok := strings.Cut(line, ": ")
		if !ok {
			continue
		}
		if _, seen := fields[key]; seen {
			return totals{}, fmt.Errorf("duplicate %q", key)
		}
		fields[key] = value
	}
	for _, key := range []string{"Actual billing", "Waste attribution", "Realized savings", "Selector savings"} {
		if fields[key] != "unknown" {
			return totals{}, fmt.Errorf("%s must be unknown", key)
		}
	}
	if fields["Rate coverage"] != "complete" {
		return totals{}, fmt.Errorf("want complete rate coverage")
	}
	var got totals
	for key, dest := range map[string]*int{"Observed job minutes": &got.observed, "Priced job minutes": &got.priced, "Modeled cost (USD cents)": &got.cents} {
		var err error
		*dest, err = strconv.Atoi(fields[key])
		if err != nil {
			return totals{}, fmt.Errorf("%s: %w", key, err)
		}
	}
	return got, nil
}

func TestRejectCollapsedTotals(t *testing.T) {
	for format, output := range map[string]string{
		"text": `Observed job minutes: 50
Actual billing: unknown
Waste attribution: unknown
Realized savings: unknown
Selector savings: unknown
Rate coverage: complete
Priced job minutes: 50
Modeled cost (USD cents): 120
`,
		"json": `{"observed_job_minutes":50,"actual_billing":null,"waste_attribution":null,
 "realized_savings":null,"selector_savings":null,
 "model_estimate":{"currency":"USD","coverage":"complete","priced_job_minutes":50,"cost_cents":120}}`,
	} {
		t.Run(format, func(t *testing.T) {
			err := checkAccounting(format, []byte(output), totals{90, 90, 200})
			if !errors.Is(err, errTotals) {
				t.Fatalf("want rejection for collapsed totals, got %v", err)
			}
		})
	}
}

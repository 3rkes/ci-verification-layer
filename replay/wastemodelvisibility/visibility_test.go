package wastemodelvisibility

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const renderer = "services/wastereport/selfserveoutput"
const fixture = "dashboard/testdata/waste-report/cases.json"

func TestPartialRatesModelVisibility(t *testing.T) {
	root := t.TempDir()
	binary := filepath.Join(root, "selfserveoutput")
	build := exec.Command("go", "build", "-buildvcs=false", "-o", binary, ".")
	build.Dir = filepath.Join("../..", renderer)
	build.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "GOPROXY=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	// Copy only the input rows. No dashboard expectations enter the replay.
	data, err := os.ReadFile(filepath.Join("../..", fixture))
	if err != nil {
		t.Fatal(err)
	}
	var cases map[string]struct {
		Changes json.RawMessage `json:"changes"`
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	input, err := json.Marshal(map[string]any{"partial_rates": cases["partial_rates"]})
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{renderer, filepath.Dir(fixture)} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, fixture), input, 0600); err != nil {
		t.Fatal(err)
	}

	for _, format := range []string{"text", "json"} {
		t.Run(format, func(t *testing.T) {
			var baseline map[string]any
			for _, mode := range []struct {
				name, flag string
				enabled    bool
			}{
				{"absent", "", false},
				{"explicit_false", "--include-model=false", false},
				{"enabled", "--include-model", true},
			} {
				t.Run(mode.name, func(t *testing.T) {
					args := []string{"--case", "partial_rates", "--format", format}
					if mode.flag != "" {
						args = append(args, mode.flag)
					}
					cmd := exec.Command(binary, args...)
					cmd.Dir = filepath.Join(root, renderer)
					out, err := cmd.Output()
					if err != nil {
						t.Fatalf("capture: %v", err)
					}
					fields, err := decode(format, out)
					if err != nil {
						t.Fatal(err)
					}
					common, model, observed, priced := expectations(format)
					if err := check(fields, common, model, mode.enabled); err != nil {
						t.Fatal(err)
					}

					changed := maps.Clone(fields)
					if mode.enabled {
						changed[observed] = number(format, 51)
					} else {
						changed[priced] = number(format, 20)
					}
					if check(changed, common, model, mode.enabled) == nil {
						t.Error("missed single-field mutation")
					}
					for key, value := range common {
						if value == nil || value == "unknown" {
							omitted := maps.Clone(fields)
							delete(omitted, key)
							if check(omitted, common, model, mode.enabled) == nil {
								t.Errorf("missed omitted %q", key)
							}
						}
					}

					for key := range model {
						delete(fields, key)
					}
					if baseline == nil {
						baseline = fields
					} else if !reflect.DeepEqual(fields, baseline) {
						t.Errorf("non-model fields changed: got %v, default %v", fields, baseline)
					}
				})
			}
		})
	}
}

// Match the native types produced by decode.
func number(format string, n int) any {
	if format == "json" {
		return float64(n)
	}
	return fmt.Sprint(n)
}

func decode(format string, out []byte) (map[string]any, error) {
	fields := make(map[string]any)
	if format == "json" {
		err := json.Unmarshal(out, &fields)
		return fields, err
	}
	for i, line := range strings.Split(strings.TrimSuffix(string(out), "\n"), "\n") {
		key, value, ok := strings.Cut(line, ": ")
		if i == 0 {
			key, value = "heading", line
		} else if !ok {
			return nil, fmt.Errorf("invalid line %q", line)
		}
		if _, exists := fields[key]; exists {
			return nil, fmt.Errorf("duplicate %q", key)
		}
		fields[key] = value
	}
	return fields, nil
}

// partial_rates has 20 minutes at 3 cents and 30 with no rate.
// The rate gap affects only the estimate. Neither row establishes savings.
func expectations(format string) (common, model map[string]any, observed, priced string) {
	const basis = "Synthetic per-change rates (fixture v1)"
	const start = "2026-11-01T00:00:00Z"
	const end = "2026-12-01T00:00:00Z"
	if format == "json" {
		return map[string]any{
				"source": "Synthetic GitHub Actions fixture", "case": "partial_rates",
				"window":               map[string]any{"from_utc": start, "to_utc": end},
				"history_completeness": "complete", "coverage_reason": nil,
				"observed_job_minutes": float64(20 + 30), "actual_billing": nil,
				"waste_attribution": nil, "realized_savings": nil, "selector_savings": nil,
			}, map[string]any{"model_estimate": map[string]any{
				"basis": basis, "currency": "USD", "coverage": "partial",
				"priced_job_minutes": float64(20), "cost_cents": float64(20 * 3),
			}}, "observed_job_minutes", "priced_job_minutes"
	}
	return map[string]any{
			"heading":                  "Synthetic GitHub Actions fixture / partial_rates",
			"Observation window (UTC)": "[" + start + ", " + end + ")",
			"History completeness":     "complete", "Observed job minutes": "50",
			"Actual billing": "unknown", "Waste attribution": "unknown",
			"Realized savings": "unknown", "Selector savings": "unknown",
		}, map[string]any{
			"Model estimate": basis, "Rate coverage": "partial",
			"Priced job minutes": "20", "Modeled cost (USD cents)": "60",
		}, "Observed job minutes", "Priced job minutes"
}

func check(fields, common, model map[string]any, enabled bool) error {
	want := maps.Clone(common)
	if enabled {
		maps.Copy(want, model)
	}
	for key, value := range want {
		got, ok := fields[key]
		if !ok {
			return fmt.Errorf("missing %q, want %v", key, value)
		}
		if !reflect.DeepEqual(got, value) {
			return fmt.Errorf("%q: got %v, want %v", key, got, value)
		}
	}
	for key := range fields {
		if _, ok := want[key]; !ok {
			return fmt.Errorf("unexpected %q: %v", key, fields[key])
		}
	}
	return nil
}

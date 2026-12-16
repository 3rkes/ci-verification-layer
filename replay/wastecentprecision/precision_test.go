package wastecentprecision

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestCentPrecision(t *testing.T) {
	// The renderer reads rates into int. Only 64-bit targets can represent
	// both 2^53 and 2^53+1, which round to the same binary64 value.
	if strconv.IntSize < 64 {
		t.Skip("renderer int cannot hold the 2^53-cent fixture")
	}
	bin := filepath.Join(t.TempDir(), "selfserveoutput")
	build := exec.Command("go", "build", "-buildvcs=false", "-o", bin, ".")
	build.Dir = "../../services/wastereport/selfserveoutput"
	build.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "GOPROXY=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	const base int64 = 1 << 53
	var dirs, cents [2]string
	for i := range dirs {
		root := t.TempDir()
		dirs[i] = filepath.Join(root, "services", "wastereport", "selfserveoutput")
		data := filepath.Join(root, "dashboard", "testdata", "waste-report")
		for _, dir := range []string{dirs[i], data} {
			if err := os.MkdirAll(dir, 0700); err != nil {
				t.Fatal(err)
			}
		}
		fixture := fmt.Sprintf(`{"complete":{"changes":[{"ci_minutes":1,"rate_cents":%d},{"ci_minutes":1,"rate_cents":%d}]}}`, base, i)
		if err := os.WriteFile(filepath.Join(data, "cases.json"), []byte(fixture), 0600); err != nil {
			t.Fatal(err)
		}
		// Each change lasts exactly one minute, so the total is the sum of rates.
		cents[i] = strconv.FormatInt(base+int64(i), 10)
	}

	for format, check := range map[string]func([]byte, string) error{"text": checkText, "json": checkJSON} {
		t.Run(format, func(t *testing.T) {
			var captures [2][]byte
			for i, dir := range dirs {
				cmd := exec.Command(bin, "-case", "complete", "-include-model", "-format", format)
				cmd.Dir = dir
				var stderr bytes.Buffer
				cmd.Stderr = &stderr
				out, err := cmd.Output()
				if err != nil {
					t.Fatalf("%s cents: %v: %s", cents[i], err, stderr.String())
				}
				if err := check(out, cents[i]); err != nil {
					t.Fatalf("%s cents: %v", cents[i], err)
				}
				captures[i] = out
			}
			for i, out := range captures {
				from, to := cents[i], cents[1-i]
				if bytes.Count(out, []byte(from)) != 1 {
					t.Fatalf("expected one occurrence of %s", from)
				}
				swapped := bytes.Replace(out, []byte(from), []byte(to), 1)
				if err := check(swapped, to); err != nil {
					t.Fatalf("invalid substitution: %v", err)
				}
				if check(swapped, from) == nil {
					t.Errorf("missed substitution of %s with %s cents", from, to)
				}
			}
		})
	}
}

func checkText(out []byte, cents string) error {
	lines := strings.Split(string(out), "\n")
	for _, want := range []string{
		"Synthetic GitHub Actions fixture / complete",
		"History completeness: complete", "Observed job minutes: 2",
		"Rate coverage: complete", "Priced job minutes: 2",
		"Modeled cost (USD cents): " + cents,
		"Actual billing: unknown", "Waste attribution: unknown",
		"Realized savings: unknown", "Selector savings: unknown",
	} {
		if !slices.Contains(lines, want) {
			return fmt.Errorf("missing %q in\n%s", want, out)
		}
	}
	return nil
}

func checkJSON(out []byte, cents string) error {
	// Raw tokens preserve exact decimal digits and distinguish null from absence.
	var report, model map[string]json.RawMessage
	if err := json.Unmarshal(out, &report); err != nil {
		return err
	}
	if err := json.Unmarshal(report["model_estimate"], &model); err != nil {
		return fmt.Errorf("model_estimate: %w", err)
	}
	for key, want := range map[string]string{
		"case": `"complete"`, "history_completeness": `"complete"`,
		"observed_job_minutes": "2", "coverage_reason": "null",
		"actual_billing": "null", "waste_attribution": "null",
		"realized_savings": "null", "selector_savings": "null",
	} {
		if got := string(report[key]); got != want {
			return fmt.Errorf("%s = %q, want %q", key, got, want)
		}
	}
	for key, want := range map[string]string{
		"currency": `"USD"`, "coverage": `"complete"`, "priced_job_minutes": "2", "cost_cents": cents,
	} {
		if got := string(model[key]); got != want {
			return fmt.Errorf("model_estimate.%s = %q, want %q", key, got, want)
		}
	}
	return nil
}

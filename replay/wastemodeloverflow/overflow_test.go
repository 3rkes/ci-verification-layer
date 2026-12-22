package wastemodeloverflow

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

const (
	renderer = "services/wastereport/selfserveoutput"
	fixture  = "dashboard/testdata/waste-report/cases.json"
)

func TestSyntheticModeledOverflow(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "selfserveoutput")
	build := exec.Command("go", "build", "-o", binary, ".")
	build.Dir = filepath.Join("../..", renderer)
	build.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "GOPROXY=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	for _, tc := range []struct {
		name          string
		minutes, rate int
		diagnostic    string
	}{
		{"product_overflow", 2, math.MaxInt/2 + 1, "modeled cost product overflow"},
		{"aggregate_overflow", 1, math.MaxInt - 79, "modeled cost sum overflow"},
		{"exact_fit", 1, math.MaxInt - 80, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, observed, cost := prepare(t, tc.minutes, tc.rate, tc.diagnostic)
			for _, format := range []string{"text", "json"} {
				for _, model := range []bool{false, true} {
					t.Run(fmt.Sprintf("%s/model=%t", format, model), func(t *testing.T) {
						checkReport(t, binary, dir, format, model, tc.diagnostic, observed, cost)
					})
				}
			}
		})
	}
}

func checkReport(t *testing.T, binary, dir, format string, model bool, diagnostic string, observed, cost uint64) {
	t.Helper()
	args := []string{"--case", "complete", "--format", format}
	if model {
		args = append(args, "--include-model")
	}
	cmd := exec.Command(binary, args...)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if model && diagnostic != "" {
		if err == nil || cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 2 || len(out) != 0 || stderr.String() != diagnostic+"\n" {
			t.Fatalf("want exit 2, empty stdout and %q; got %v stdout=%q stderr=%q", diagnostic, err, out, stderr.String())
		}
		return
	}
	if err != nil || stderr.Len() != 0 {
		t.Fatalf("render: %v stderr=%q", err, stderr.String())
	}
	if format == "json" {
		checkJSON(t, out, model, observed, cost)
		return
	}
	want := fmt.Sprintf(`Synthetic GitHub Actions fixture / complete
Observation window (UTC): [2026-11-01T00:00:00Z, 2026-12-01T00:00:00Z)
History completeness: complete
Observed job minutes: %d
Actual billing: unknown
Waste attribution: unknown
Realized savings: unknown
Selector savings: unknown
`, observed)
	if model {
		want += fmt.Sprintf("Model estimate: Synthetic per-change rates (fixture v1)\nRate coverage: complete\nPriced job minutes: %d\nModeled cost (USD cents): %d\n", observed, cost)
	}
	if string(out) != want {
		t.Fatalf("got %q, want %q", out, want)
	}
}
func checkJSON(t *testing.T, out []byte, model bool, observed, cost uint64) {
	t.Helper()
	var got struct {
		History string          `json:"history_completeness"`
		Minutes uint64          `json:"observed_job_minutes"`
		Model   json.RawMessage `json:"model_estimate"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if got.History != "complete" || got.Minutes != observed || (got.Model != nil) != model {
		t.Fatalf("want complete history, %d minutes, model=%t; got %s", observed, model, out)
	}
	if model {
		var estimate struct {
			Priced uint64 `json:"priced_job_minutes"`
			Cost   uint64 `json:"cost_cents"`
		}
		if err := json.Unmarshal(got.Model, &estimate); err != nil {
			t.Fatal(err)
		}
		if estimate.Priced != observed || estimate.Cost != cost {
			t.Fatalf("want %d priced minutes and %d cents; got %s", observed, cost, got.Model)
		}
	}
}

func prepare(t *testing.T, minutes, rate int, diagnostic string) (string, uint64, uint64) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("../..", fixture))
	if err != nil {
		t.Fatal(err)
	}
	var cases struct {
		Complete struct {
			Changes []struct {
				Minutes int `json:"ci_minutes"`
				Rate    int `json:"rate_cents"`
			} `json:"changes"`
		} `json:"complete"`
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	rows := cases.Complete.Changes
	if len(rows) != 2 || rows[0].Minutes != 40 || rows[0].Rate != 2 {
		t.Fatal("expected two complete rows starting with 40 minutes at 2 cents")
	}
	rows[1].Minutes, rows[1].Rate = minutes, rate

	// The only varied product is at most MaxInt+1. Even with the first
	// row's 80 cents the true sum fits in uint64 on both 32 and 64 bit.
	observed := uint64(rows[0].Minutes) + uint64(minutes)
	product := uint64(minutes) * uint64(rate)
	cost := uint64(rows[0].Minutes)*uint64(rows[0].Rate) + product
	if observed > math.MaxInt || (product > math.MaxInt) != (diagnostic == "modeled cost product overflow") ||
		(cost > math.MaxInt) != (diagnostic != "") || (diagnostic == "" && cost != math.MaxInt) {
		t.Fatalf("wrong boundary: minutes=%d product=%d cost=%d", observed, product, cost)
	}
	data, err = json.Marshal(cases)
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	dir, path := filepath.Join(root, renderer), filepath.Join(root, fixture)
	for _, d := range []string{dir, filepath.Dir(path)} {
		if err := os.MkdirAll(d, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return dir, observed, cost
}

package wasteunpricedrows

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"

	"testing"
)

const (
	commandDir = "services/wastereport/selfserveoutput"
	fixture    = "dashboard/testdata/waste-report/cases.json"
)

func TestSyntheticUnpricedRows(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "selfserveoutput")
	build := exec.Command("go", "build", "-o", binary, ".")
	build.Dir = filepath.Join("../..", commandDir)
	build.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "GOPROXY=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	// Both rows contribute to 20 + 30 observed minutes. Only a known
	// rate contributes to the subtotal, even when 20 * 0 is zero.
	for _, tc := range []struct {
		name         string
		zeroRate     bool
		textTail     string
		priced, cost any
	}{
		{"all_null", false, "Priced job minutes: 0\nModeled cost (USD cents): unknown\n", float64(0), nil},
		{"explicit_zero", true, "Priced job minutes: 20\nModeled cost (USD cents): 0\n", float64(20), float64(0)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := prepareFixture(t, tc.zeroRate)
			run := func(t *testing.T, format string) []byte {
				t.Helper()
				cmd := exec.Command(binary, "--case", "partial_rates", "--include-model", "--format", format)
				cmd.Dir = dir
				out, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("%s: %v\n%s", format, err, out)
				}
				return out
			}
			t.Run("text", func(t *testing.T) {
				want := `Synthetic GitHub Actions fixture / partial_rates
Observation window (UTC): [2026-11-01T00:00:00Z, 2026-12-01T00:00:00Z)
History completeness: complete
Observed job minutes: 50
Actual billing: unknown
Waste attribution: unknown
Realized savings: unknown
Selector savings: unknown
Model estimate: Synthetic per-change rates (fixture v1)
Rate coverage: partial
` + tc.textTail
				if got := string(run(t, "text")); got != want {
					t.Errorf("got:\n%swant:\n%s", got, want)
				}
			})
			t.Run("json", func(t *testing.T) {
				var got map[string]any
				if err := json.Unmarshal(run(t, "json"), &got); err != nil {
					t.Fatal(err)
				}
				model, ok := got["model_estimate"].(map[string]any)
				if !ok {
					t.Fatalf("missing or invalid model: %v", got)
				}
				checkFields(t, got, map[string]any{
					"source": "Synthetic GitHub Actions fixture", "case": "partial_rates",
					"history_completeness": "complete", "observed_job_minutes": float64(50), "actual_billing": nil,
				})
				checkFields(t, model, map[string]any{
					"coverage": "partial", "currency": "USD", "priced_job_minutes": tc.priced, "cost_cents": tc.cost,
				})
			})
		})
	}
}

// Missing fields must not pass for explicit nulls.
func checkFields(t *testing.T, got, want map[string]any) {
	t.Helper()
	for key, value := range want {
		if v, ok := got[key]; !ok || v != value {
			t.Errorf("%s: got %#v (present=%t), want %#v", key, v, ok, value)
		}
	}
}

func prepareFixture(t *testing.T, zeroRate bool) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("../..", fixture))
	if err != nil {
		t.Fatal(err)
	}
	// Keep only the synthetic input rows. Dashboard expectations describe
	// the original rates and are not an oracle for either variant.
	var cases struct {
		Partial struct {
			Changes []map[string]json.RawMessage `json:"changes"`
		} `json:"partial_rates"`
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	rows := cases.Partial.Changes
	var twenty, thirty map[string]json.RawMessage
	for _, row := range rows {
		switch string(row["ci_minutes"]) {
		case "20":
			twenty = row
		case "30":
			thirty = row
		}
	}
	if len(rows) != 2 || twenty == nil || thirty == nil {
		t.Fatalf("expected one 20-minute and one 30-minute row, got %s", data)
	}
	twenty["rate_cents"] = json.RawMessage("null")
	thirty["rate_cents"] = json.RawMessage("null")
	if zeroRate {
		twenty["rate_cents"] = json.RawMessage("0")
	}
	data, err = json.Marshal(cases)
	if err != nil {
		t.Fatal(err)
	}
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
	return dir
}

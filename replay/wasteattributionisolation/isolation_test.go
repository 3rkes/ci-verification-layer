package wasteattributionisolation

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// Synthetic complete case: 40 + 10 job minutes, 40*2 + 10*4 USD cents.
// Closed expectations reject extra dashboard fields and leaked marker values.
const wantText = `Synthetic GitHub Actions fixture / complete
Observation window (UTC): [2026-11-01T00:00:00Z, 2026-12-01T00:00:00Z)
History completeness: complete
Observed job minutes: 50
Actual billing: unknown
Waste attribution: unknown
Realized savings: unknown
Selector savings: unknown
Model estimate: Synthetic per-change rates (fixture v1)
Rate coverage: complete
Priced job minutes: 50
Modeled cost (USD cents): 120
`

const wantJSON = `{
 "source":"Synthetic GitHub Actions fixture",
 "case":"complete",
 "window":{"from_utc":"2026-11-01T00:00:00Z","to_utc":"2026-12-01T00:00:00Z"},
 "history_completeness":"complete",
 "coverage_reason":null,
 "observed_job_minutes":50,
 "actual_billing":null,
 "waste_attribution":null,
 "realized_savings":null,
 "selector_savings":null,
 "model_estimate":{
  "basis":"Synthetic per-change rates (fixture v1)",
  "currency":"USD",
  "coverage":"complete",
  "priced_job_minutes":50,
  "cost_cents":120
 }
}`

// Preserve duplicate fields, including any claim followed by a null.
func matchesJSON(data []byte) bool {
	var got, want bytes.Buffer
	return json.Compact(&got, data) == nil && json.Compact(&want, []byte(wantJSON)) == nil && bytes.Equal(got.Bytes(), want.Bytes())
}

func matchesText(data []byte) bool { return string(data) == wantText }

func TestSyntheticWasteAttributionIsolation(t *testing.T) {
	const module = "services/wastereport/selfserveoutput"
	const fixture = "dashboard/testdata/waste-report/cases.json"
	root := t.TempDir()
	cwd := filepath.Join(root, module)
	path := filepath.Join(root, fixture)
	for _, dir := range []string{cwd, filepath.Dir(path)} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	binary := filepath.Join(root, "report")
	build := exec.Command("go", "build", "-o", binary, ".")
	build.Dir = filepath.Join("../..", module)
	build.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "GOPROXY=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	original, err := os.ReadFile(filepath.Join("../..", fixture))
	if err != nil {
		t.Fatal(err)
	}
	var cases map[string]struct {
		Changes  []map[string]any `json:"changes"`
		Expected map[string]any   `json:"expected"`
	}
	if err := json.Unmarshal(original, &cases); err != nil {
		t.Fatal(err)
	}
	complete := cases["complete"]
	if len(complete.Changes) != 2 || complete.Expected == nil {
		t.Fatal("missing complete fixture inputs")
	}
	row := complete.Changes[0]
	row["author"] = "synthetic-author-871"
	row["unrelated_minutes"] = 87101
	row["flaky_retries"] = map[string]int{"synthetic-retry-871": 87102}
	complete.Expected["estimated_savings"] = "$871.03"
	perturbed, err := json.Marshal(cases)
	if err != nil {
		t.Fatal(err)
	}

	for _, view := range []struct {
		format        string
		matches       func([]byte) bool
		before, after string
	}{
		{"text", matchesText, "Realized savings: unknown", "Realized savings: 37"},
		{"json", matchesJSON, `"selector_savings": null`, `"selector_savings": 37`},
	} {
		t.Run(view.format, func(t *testing.T) {
			run := func(name string, input []byte) []byte {
				t.Helper()
				if err := os.WriteFile(path, input, 0600); err != nil {
					t.Fatal(err)
				}
				cmd := exec.Command(binary, "--case", "complete", "--include-model", "--format", view.format)
				cmd.Dir = cwd
				out, err := cmd.CombinedOutput()
				if err != nil || !view.matches(out) {
					t.Fatalf("%s synthetic report (err=%v):\n%s", name, err, out)
				}
				return out
			}
			baseline := run("original", original)
			changed := run("perturbed", perturbed)
			if !bytes.Equal(baseline, changed) {
				t.Fatal("dashboard hints changed native output")
			}
			t.Run("reject_claimed_savings", func(t *testing.T) {
				injected := bytes.Replace(changed, []byte(view.before), []byte(view.after), 1)
				if bytes.Equal(changed, injected) || (view.format == "json" && !json.Valid(injected)) {
					t.Fatal("failed to inject savings claim")
				}
				if view.matches(injected) {
					t.Fatal("accepted claimed savings")
				}
			})
		})
	}
}

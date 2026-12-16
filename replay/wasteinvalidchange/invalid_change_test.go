package wasteinvalidchange_test

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

// Synthetic only. The two changes give 40 + 10 minutes and 40*2 + 10*4 cents.
func TestSyntheticInvalidSecondChange(t *testing.T) {
	const command = "services/wastereport/selfserveoutput"
	const fixture = "dashboard/testdata/waste-report/cases.json"
	binary := filepath.Join(t.TempDir(), "report")
	build := exec.Command("go", "build", "-o", binary, ".")
	build.Dir = filepath.Join("../..", command)
	build.Env = append(build.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "GOPROXY=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	valid, err := os.ReadFile(filepath.Join("../..", fixture))
	if err != nil {
		t.Fatal(err)
	}
	// Locate the second complete change without re-encoding any other field.
	var cases struct {
		Complete struct{ Changes []json.RawMessage }
	}
	if err := json.Unmarshal(valid, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases.Complete.Changes) != 2 {
		t.Fatal("expected two complete changes")
	}
	second := cases.Complete.Changes[1]
	target := []byte(`"ci_minutes": 10,`)
	if bytes.Count(valid, second) != 1 || bytes.Count(second, target) != 1 {
		t.Fatal("cannot isolate second complete timing")
	}
	for _, tc := range []struct{ name, value string }{
		{"null", "null"}, {"negative", "-1"}, {"fractional", "10.5"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			dir := filepath.Join(root, command)
			path := filepath.Join(root, fixture)
			for _, d := range []string{dir, filepath.Dir(path)} {
				if err := os.MkdirAll(d, 0700); err != nil {
					t.Fatal(err)
				}
			}
			row := bytes.Replace(second, target, []byte(`"ci_minutes": `+tc.value+","), 1)
			invalid := bytes.Replace(valid, second, row, 1)
			for _, stage := range []struct {
				name   string
				data   []byte
				refuse bool
			}{
				{"control", valid, false}, {"invalid", invalid, true}, {"restored", valid, false},
			} {
				if err := os.WriteFile(path, stage.data, 0600); err != nil {
					t.Fatal(err)
				}
				t.Run(stage.name, func(t *testing.T) { checkReports(t, binary, dir, stage.refuse) })
			}
		})
	}
}

func checkReports(t *testing.T, binary, dir string, refuse bool) {
	for _, format := range []string{"text", "json"} {
		for _, mode := range []string{"plain", "model"} {
			t.Run(format+"/"+mode, func(t *testing.T) {
				args := []string{"--case", "complete", "--format", format}
				if mode == "model" {
					args = append(args, "--include-model")
				}
				cmd := exec.Command(binary, args...)
				cmd.Dir = dir
				stdout, err := cmd.Output()
				if refuse {
					// No subtotal, empty report or even whitespace may escape.
					if exit, ok := err.(*exec.ExitError); !ok || exit.ExitCode() <= 0 || len(stdout) != 0 {
						t.Fatalf("want nonzero exit and empty stdout, got %v and %q", err, stdout)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				if format == "text" {
					checkText(t, string(stdout), mode == "model")
				} else {
					checkJSON(t, stdout, mode == "model")
				}
			})
		}
	}
}

func checkText(t *testing.T, got string, model bool) {
	t.Helper()
	want := `Synthetic GitHub Actions fixture / complete
Observation window (UTC): [2026-11-01T00:00:00Z, 2026-12-01T00:00:00Z)
History completeness: complete
Observed job minutes: 50
Actual billing: unknown
Waste attribution: unknown
Realized savings: unknown
Selector savings: unknown
`
	if model {
		want += `Model estimate: Synthetic per-change rates (fixture v1)
Rate coverage: complete
Priced job minutes: 50
Modeled cost (USD cents): 120
`
	}
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func checkJSON(t *testing.T, data []byte, model bool) {
	t.Helper()
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"source": "Synthetic GitHub Actions fixture", "case": "complete",
		"window":               map[string]any{"from_utc": "2026-11-01T00:00:00Z", "to_utc": "2026-12-01T00:00:00Z"},
		"history_completeness": "complete", "coverage_reason": nil,
		"observed_job_minutes": 50.0, "actual_billing": nil, "waste_attribution": nil,
		"realized_savings": nil, "selector_savings": nil,
	}
	if model {
		want["model_estimate"] = map[string]any{
			"basis": "Synthetic per-change rates (fixture v1)", "currency": "USD", "coverage": "complete",
			"priced_job_minutes": 50.0, "cost_cents": 120.0,
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %s, want %v", data, want)
	}
}

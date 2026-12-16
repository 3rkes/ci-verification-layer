package wasteinputkeys

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
)

var duplicateMinutes = errors.New("duplicate ci_minutes")

// Inspect object members before decoding would discard earlier values.
// Each change gets its own key scope.
func checkSource(d *json.Decoder) error {
	tok, err := d.Token()
	if err != nil {
		return err
	}
	if tok != json.Delim('{') && tok != json.Delim('[') {
		return nil
	}
	seen := false
	for d.More() {
		if tok == json.Delim('{') {
			key, err := d.Token()
			if err != nil {
				return err
			}
			if key == "ci_minutes" {
				if seen {
					return duplicateMinutes
				}
				seen = true
			}
		}
		if err := checkSource(d); err != nil {
			return err
		}
	}
	_, err = d.Token()
	return err
}

func TestSourceMinutes(t *testing.T) {
	const service = "services/wastereport/selfserveoutput"
	const fixture = "dashboard/testdata/waste-report/cases.json"
	raw, err := os.ReadFile(filepath.Join("../..", fixture))
	if err != nil {
		t.Fatal(err)
	}
	const first = `"ci_minutes": 40`
	pos := bytes.Index(raw, []byte(`"ci_minutes"`))
	if pos < 0 || !bytes.Contains(raw[:pos], []byte(`"complete"`)) || !bytes.HasPrefix(raw[pos:], []byte(first+",")) {
		t.Fatal("first minutes member changed")
	}

	bin := filepath.Join(t.TempDir(), "report")
	build := exec.Command("go", "build", "-buildvcs=false", "-o", bin, ".")
	build.Dir = filepath.Join("../..", service)
	build.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "GOPROXY=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v: %s", err, out)
	}

	const second = `"ci_minutes": 41`
	for _, tc := range []struct {
		name, members string
		total         int
		sourceErr     error
	}{
		{"unique40", first, 40 + 10, nil},
		{"unique41", second, 41 + 10, nil},
		{"40then41", first + ", " + second, 0, duplicateMinutes},
		{"41then40", second + ", " + first, 0, duplicateMinutes},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := bytes.Replace(raw, []byte(first), []byte(tc.members), 1)
			if !json.Valid(source) {
				t.Fatal("invalid mutation")
			}
			sourceErr := checkSource(json.NewDecoder(bytes.NewReader(source)))
			if sourceErr != tc.sourceErr {
				t.Fatalf("source: got %v, want %v", sourceErr, tc.sourceErr)
			}
			root := t.TempDir()
			dir := filepath.Join(root, service)
			path := filepath.Join(root, fixture)
			for _, p := range []string{dir, filepath.Dir(path)} {
				if err := os.MkdirAll(p, 0700); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(path, source, 0600); err != nil {
				t.Fatal(err)
			}
			for _, format := range []string{"text", "json"} {
				t.Run(format, func(t *testing.T) {
					cmd := exec.Command(bin, "-case", "complete", "-format", format)
					cmd.Dir = dir
					out, runErr := cmd.Output()
					if runErr != nil {
						var exit *exec.ExitError
						if sourceErr == duplicateMinutes && errors.As(runErr, &exit) && exit.ExitCode() > 0 && len(out) == 0 {
							t.Log("ambiguous source excluded; command refused with empty stdout")
							return
						}
						t.Fatalf("command: %v, stdout %q", runErr, out)
					}
					// A consistent rendering cannot resolve an ambiguous source.
					if sourceErr == duplicateMinutes {
						for _, n := range []int{40 + 10, 41 + 10} {
							if matches(format, out, n) {
								t.Logf("ambiguous source excluded; command emitted %d observed minutes", n)
								return
							}
						}
					} else if matches(format, out, tc.total) {
						return
					}
					t.Fatalf("unexpected report: %s", out)
				})
			}
		})
	}
}

// Compare the native formats separately. Missing keys differ from JSON
// null, just as missing lines differ from explicit unknowns.
func matches(format string, out []byte, total int) bool {
	if format == "text" {
		return string(out) == fmt.Sprintf(`Synthetic GitHub Actions fixture / complete
Observation window (UTC): [2026-11-01T00:00:00Z, 2026-12-01T00:00:00Z)
History completeness: complete
Observed job minutes: %d
Actual billing: unknown
Waste attribution: unknown
Realized savings: unknown
Selector savings: unknown
`, total)
	}
	var got map[string]any
	if json.Unmarshal(out, &got) != nil {
		return false
	}
	return reflect.DeepEqual(got, map[string]any{
		"source": "Synthetic GitHub Actions fixture", "case": "complete",
		"window":               map[string]any{"from_utc": "2026-11-01T00:00:00Z", "to_utc": "2026-12-01T00:00:00Z"},
		"history_completeness": "complete", "coverage_reason": nil,
		"observed_job_minutes": float64(total), "actual_billing": nil,
		"waste_attribution": nil, "realized_savings": nil, "selector_savings": nil,
	})
}

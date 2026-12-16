package wastegapcontradiction

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// The evidence deliberately excludes the fixture's expected block.
func requireGap(t *testing.T, data []byte) {
	t.Helper()
	var f struct {
		From   time.Time `json:"from_utc"`
		To     time.Time `json:"to_utc"`
		Parent struct {
			Created time.Time `json:"created_at"`
			Attempt int
			Started time.Time `json:"job_started_at"`
		} `json:"synthetic_parent"`
		Listing struct {
			Runs []json.RawMessage
			Next json.RawMessage `json:"next_page"`
		} `json:"created_window_listing"`
	}
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatal(err)
	}
	p := f.Parent
	if f.From.UTC().Format(time.RFC3339Nano) != "2026-11-01T00:00:00Z" || f.To.UTC().Format(time.RFC3339Nano) != "2026-12-01T00:00:00Z" ||
		p.Attempt != 2 || p.Created.UTC().Format(time.RFC3339Nano) != "2026-10-31T23:00:00Z" || p.Started.UTC().Format(time.RFC3339Nano) != "2026-11-01T02:00:00Z" {
		t.Fatalf("unexpected synthetic window or retry: %+v", f)
	}
	inside := func(at time.Time) bool { return !at.Before(f.From) && at.Before(f.To) }
	if inside(p.Created) || !inside(p.Started) || f.Listing.Runs == nil || len(f.Listing.Runs) != 0 || string(f.Listing.Next) != "null" {
		t.Fatalf("missing evidence of an in-window retry absent from the terminal listing: %+v", f)
	}
}

func contradictoryCopy(t *testing.T, data []byte) []byte {
	t.Helper()
	var fixture map[string]json.RawMessage
	var expected map[string]json.RawMessage
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(fixture["expected"], &expected); err != nil {
		t.Fatal(err)
	}
	expected["state"] = json.RawMessage(`"complete"`)
	expected["reason"] = json.RawMessage("null")
	var err error
	fixture["expected"], err = json.Marshal(expected)
	if err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(fixture)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// Only the known false claim is a successful negative control. Malformed
// reports, zero minutes and unrelated discrepancies fail the test.
func acceptText(t *testing.T, data []byte) bool {
	t.Helper()
	const want = `Synthetic GitHub Actions fixture / created_window_gap
Observation window (UTC): [2026-11-01T00:00:00Z, 2026-12-01T00:00:00Z)
History completeness: partial
Coverage reason: truncated
Observed job minutes: unknown
Actual billing: unknown
Waste attribution: unknown
Realized savings: unknown
Selector savings: unknown
`
	if string(data) == want {
		return true
	}
	if string(data) != strings.Replace(want, "partial\nCoverage reason: truncated", "complete", 1) {
		t.Fatalf("unexpected native text: %q", data)
	}
	return false
}

func acceptJSON(t *testing.T, data []byte) bool {
	t.Helper()
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"source": "Synthetic GitHub Actions fixture", "case": "created_window_gap",
		"window":               map[string]any{"from_utc": "2026-11-01T00:00:00Z", "to_utc": "2026-12-01T00:00:00Z"},
		"history_completeness": "partial", "coverage_reason": "truncated",
		"observed_job_minutes": nil, "actual_billing": nil, "waste_attribution": nil,
		"realized_savings": nil, "selector_savings": nil,
	}
	if reflect.DeepEqual(got, want) {
		return true
	}
	want["history_completeness"] = "complete"
	want["coverage_reason"] = nil
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("unexpected native JSON: %s", data)
	}
	return false
}

func TestSyntheticCreatedWindowGap(t *testing.T) {
	const module = "services/wastereport/selfserveoutput"
	const fixture = "api/history/created-window-gap.json"
	stock, err := os.ReadFile(filepath.Join("../..", fixture))
	if err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(t.TempDir(), "selfserveoutput")
	build := exec.Command("go", "build", "-o", binary, ".")
	build.Dir = filepath.Join("../..", module)
	build.Env = append(build.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "GOPROXY=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v: %s", err, out)
	}

	for _, tc := range []struct {
		name         string
		data         []byte
		wantAccepted bool
	}{
		{"stock", stock, true},
		{"contradiction", contradictoryCopy(t, stock), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Both inputs have the same gap, so only partial/truncated with
			// unknown minutes can be accepted, even if the formats agree.
			requireGap(t, tc.data)
			root := t.TempDir()
			dir := filepath.Join(root, module)
			path := filepath.Join(root, fixture)
			for _, d := range []string{dir, filepath.Dir(path)} {
				if err := os.MkdirAll(d, 0700); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(path, tc.data, 0600); err != nil {
				t.Fatal(err)
			}
			for _, format := range []struct {
				name   string
				accept func(*testing.T, []byte) bool
			}{
				{"text", acceptText}, {"json", acceptJSON},
			} {
				t.Run(format.name, func(t *testing.T) {
					cmd := exec.Command(binary, "--case", "created_window_gap", "--format", format.name)
					cmd.Dir = dir
					var stderr strings.Builder
					cmd.Stderr = &stderr
					out, err := cmd.Output()
					if err != nil {
						exit, ok := err.(*exec.ExitError)
						if !ok || tc.wantAccepted || exit.ExitCode() != 2 || len(out) != 0 || strings.TrimSpace(stderr.String()) == "" {
							t.Fatalf("command failed: %v, stdout=%q, stderr=%q", err, out, stderr.String())
						}
						t.Logf("renderer refused contradictory input without a report: %s", stderr.String())
						return
					}
					accepted := format.accept(t, out)
					if accepted != tc.wantAccepted {
						t.Fatalf("acceptance=%t, want %t: %s", accepted, tc.wantAccepted, out)
					}
					t.Logf("renderer emitted report, independent acceptance=%t", accepted)
				})
			}
		})
	}
}

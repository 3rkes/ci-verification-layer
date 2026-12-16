package wasteinputorigin

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const (
	module  = "services/wastereport/selfserveoutput"
	fixture = "dashboard/testdata/waste-report/cases.json"
	source  = "Synthetic GitHub Actions fixture"
	from    = "2026-11-01T00:00:00Z"
	to      = "2026-12-01T00:00:00Z"
)

type layout struct {
	dir   string
	input []byte
}

func mirror(t *testing.T, input []byte) layout {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, module)
	path := filepath.Join(root, fixture)
	for _, d := range []string{dir, filepath.Dir(path)} {
		if err := os.MkdirAll(d, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(path, input, 0600); err != nil {
		t.Fatal(err)
	}
	return layout{dir, input}
}

func (l layout) path() string {
	return filepath.Join(l.dir, "../../..", fixture)
}

// Check the lookup location immediately before launch. Report labels alone
// cannot tell which copy was read. This is no cryptographic guarantee.
func (l layout) run(t *testing.T, binary, format string, missing bool) []byte {
	t.Helper()
	cmd := exec.Command(binary, "--case", "complete", "--format", format)
	cmd.Dir = l.dir
	data, err := os.ReadFile(l.path())
	if missing {
		if !os.IsNotExist(err) {
			t.Fatalf("expected absent %s, got %v", l.path(), err)
		}
	} else if err != nil || !bytes.Equal(data, l.input) {
		t.Fatalf("unexpected input at %s (read error %v)", l.path(), err)
	}
	out, err := cmd.Output()
	if missing {
		exit, ok := err.(*exec.ExitError)
		if !ok || exit.ExitCode() <= 0 || len(out) != 0 {
			t.Fatalf("expected clean refusal, got %v, stdout %q", err, out)
		}
		return nil
	}
	if err != nil {
		t.Fatalf("%s: %v, stdout %q", l.dir, err, out)
	}
	return out
}

func textMinutes(t *testing.T, out []byte) int {
	t.Helper()
	lines := strings.Split(string(out), "\n")
	const prefix = "Observed job minutes: "
	if len(lines) < 4 || lines[0] != source+" / complete" ||
		lines[1] != "Observation window (UTC): ["+from+", "+to+")" ||
		strings.Count(string(out), prefix) != 1 || strings.Contains(string(out), "Model estimate:") {
		t.Fatalf("unexpected text report: %s", out)
	}
	value, found := strings.CutPrefix(lines[3], prefix)
	n, err := strconv.Atoi(value)
	if !found || err != nil {
		t.Fatalf("invalid observed minutes: %q", lines[3])
	}
	return n
}

func jsonMinutes(t *testing.T, out []byte) int {
	t.Helper()
	var report struct {
		Source, Case string
		Window       struct {
			From string `json:"from_utc"`
			To   string `json:"to_utc"`
		}
		Minutes *int            `json:"observed_job_minutes"`
		Model   json.RawMessage `json:"model_estimate"`
	}
	if err := json.Unmarshal(out, &report); err != nil {
		t.Fatal(err)
	}
	if report.Source != source || report.Case != "complete" || report.Window.From != from || report.Window.To != to || report.Minutes == nil || report.Model != nil {
		t.Fatalf("unexpected JSON report: %s", out)
	}
	return *report.Minutes
}

func TestWasteInputOrigin(t *testing.T) {
	for key, value := range map[string]string{"GOWORK": "off", "GOTOOLCHAIN": "local", "GOPROXY": "off"} {
		t.Setenv(key, value)
	}
	binary := filepath.Join(t.TempDir(), "report")
	build := exec.Command("go", "build", "-o", binary, ".")
	build.Dir = filepath.Join("../..", module)
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	original, err := os.ReadFile(filepath.Join("../..", fixture))
	if err != nil {
		t.Fatal(err)
	}
	before := []byte(`"ci_minutes": 40`)
	if bytes.Count(original, before) != 1 {
		t.Fatal("expected one 40-minute change")
	}
	stale := mirror(t, original)
	fresh := mirror(t, bytes.Replace(original, before, []byte(`"ci_minutes": 39`), 1))
	for _, view := range []struct {
		format  string
		minutes func(*testing.T, []byte) int
	}{{"text", textMinutes}, {"json", jsonMinutes}} {
		t.Run(view.format, func(t *testing.T) {
			const freshMinutes = 39 + 10
			check := func(l layout, want int) {
				t.Helper()
				if got := view.minutes(t, l.run(t, binary, view.format, false)); got != want {
					t.Fatalf("%s: got %d minutes, want %d", l.dir, got, want)
				}
			}
			check(stale, 40+10)
			check(fresh, freshMinutes)
			// Deliberately use the wrong working directory for the fresh expectation.
			got := view.minutes(t, stale.run(t, binary, view.format, false))
			if got-freshMinutes != 1 {
				t.Fatalf("expected a one-minute stale mismatch, got %d vs %d", got, freshMinutes)
			}

			path := fresh.path()
			if err := os.Rename(path, path+".held"); err != nil {
				t.Fatal(err)
			}
			fresh.run(t, binary, view.format, true)
			check(stale, 40+10)
			if err := os.Rename(path+".held", path); err != nil {
				t.Fatal(err)
			}
			check(fresh, freshMinutes)
		})
	}
}

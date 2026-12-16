package wastegapinterval

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	cli     = "services/wastereport/selfserveoutput"
	fixture = "api/history/created-window-gap.json"
)

type bounds struct {
	From string `json:"from_utc"`
	To   string `json:"to_utc"`
}

func (b bounds) valid() bool {
	const utc = "2006-01-02T15:04:05Z"
	start, startErr := time.Parse(utc, b.From)
	end, endErr := time.Parse(utc, b.To)
	return startErr == nil && endErr == nil && start.Before(end)
}

func TestCreatedWindowGap(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("../..", fixture))
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		bounds
		Expected struct{ State, Reason string }
	}
	if err := json.Unmarshal(data, &source); err != nil {
		t.Fatal(err)
	}
	from, to := source.From, source.To
	history := source.Expected
	if from != "2026-11-01T00:00:00Z" || to != "2026-12-01T00:00:00Z" || history.State != "partial" || history.Reason != "truncated" {
		t.Fatal("unexpected synthetic control")
	}

	binary := filepath.Join(t.TempDir(), "report")
	build := exec.Command("go", "build", "-buildvcs=false", "-o", binary, ".")
	build.Dir = filepath.Join("../..", cli)
	build.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "GOPROXY=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v: %s", err, out)
	}

	for _, tc := range []struct {
		name   string
		input  bounds
		accept bool
	}{
		{"control", source.bounds, true},
		{"reversed", bounds{to, from}, false},
		{"equal", bounds{from, from}, false},
		{"malformed_from", bounds{"2026-11-31T00:00:00Z", to}, false},
		{"malformed_to", bounds{from, "2026-12-32T00:00:00Z"}, false},
	} {
		for _, format := range []string{"text", "json"} {
			t.Run(tc.name+"/"+format, func(t *testing.T) {
				root := t.TempDir()
				dir, path := filepath.Join(root, cli), filepath.Join(root, fixture)
				for _, d := range []string{dir, filepath.Dir(path)} {
					if err := os.MkdirAll(d, 0700); err != nil {
						t.Fatal(err)
					}
				}
				// Preserve the entire history object and all other source evidence.
				var copyData map[string]json.RawMessage
				if err := json.Unmarshal(data, &copyData); err != nil {
					t.Fatal(err)
				}
				for key, value := range map[string]string{"from_utc": tc.input.From, "to_utc": tc.input.To} {
					encoded, err := json.Marshal(value)
					if err != nil {
						t.Fatal(err)
					}
					copyData[key] = encoded
				}
				payload, err := json.Marshal(copyData)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, payload, 0600); err != nil {
					t.Fatal(err)
				}
				cmd := exec.Command(binary, "--case", "created_window_gap", "--format", format)
				cmd.Dir = dir
				out, err := cmd.Output()
				if err != nil {
					exit, ok := err.(*exec.ExitError)
					if !tc.accept && ok && exit.Exited() && len(out) == 0 && !strings.Contains(string(exit.Stderr), "panic:") && !strings.Contains(string(exit.Stderr), "fatal error:") {
						return
					}
					t.Fatalf("unexpected exit: %v, stdout %q", err, out)
				}
				got := reportWindow(t, format, out, history.State, history.Reason)
				// Agreement alone cannot establish a valid half-open interval.
				if accepted := got.valid() && got == tc.input; accepted != tc.accept {
					t.Fatalf("window %+v for input %+v: accepted=%t", got, tc.input, accepted)
				}
			})
		}
	}
}

func reportWindow(t *testing.T, format string, out []byte, state, reason string) bounds {
	t.Helper()
	if format == "json" {
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(out, &fields); err != nil {
			t.Fatal(err)
		}
		var window map[string]string
		if err := json.Unmarshal(fields["window"], &window); err != nil {
			t.Fatal(err)
		}
		from, hasFrom := window["from_utc"]
		to, hasTo := window["to_utc"]
		if !hasFrom || !hasTo || string(fields["history_completeness"]) != `"`+state+`"` || string(fields["coverage_reason"]) != `"`+reason+`"` {
			t.Fatalf("unexpected gap report: %s", out)
		}
		for _, key := range []string{"observed_job_minutes", "actual_billing", "waste_attribution", "realized_savings", "selector_savings"} {
			if string(fields[key]) != "null" {
				t.Fatalf("%s must be explicitly null", key)
			}
		}
		return bounds{from, to}
	}
	lines := strings.Split(strings.TrimSuffix(string(out), "\n"), "\n")
	if len(lines) != 9 || lines[0] != "Synthetic GitHub Actions fixture / created_window_gap" {
		t.Fatalf("unexpected text report: %s", out)
	}
	for i, want := range []string{"History completeness: " + state, "Coverage reason: " + reason, "Observed job minutes: unknown", "Actual billing: unknown", "Waste attribution: unknown", "Realized savings: unknown", "Selector savings: unknown"} {
		if lines[i+2] != want {
			t.Fatalf("got %q, want %q", lines[i+2], want)
		}
	}
	raw, left := strings.CutPrefix(lines[1], "Observation window (UTC): [")
	raw, right := strings.CutSuffix(raw, ")")
	from, to, split := strings.Cut(raw, ", ")
	if !left || !right || !split {
		t.Fatalf("expected half-open UTC interval: %q", lines[1])
	}
	return bounds{from, to}
}

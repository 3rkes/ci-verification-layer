package wastecaseidentity_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

type model struct {
	Priced   int    `json:"priced_job_minutes"`
	Coverage string `json:"coverage"`
	Cents    int    `json:"cost_cents"`
}

type report struct {
	Case     string `json:"case"`
	Observed int    `json:"observed_job_minutes"`
	Model    model  `json:"model_estimate"`
}

// Use only the requested history's rows, ignoring the dashboard's expected display.
func expectations(t *testing.T, data []byte) map[string]report {
	t.Helper()
	var cases map[string]struct {
		Changes []struct {
			Minutes int  `json:"ci_minutes"`
			Rate    *int `json:"rate_cents"`
		}
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	want := make(map[string]report)
	for name, anchor := range map[string]model{
		"complete":      {50, "complete", 120},
		"partial_rates": {20, "partial", 60},
	} {
		r := report{Case: name}
		for _, row := range cases[name].Changes {
			r.Observed += row.Minutes
			if row.Rate != nil {
				r.Model.Priced += row.Minutes
				r.Model.Cents += row.Minutes * *row.Rate
			}
		}
		r.Model.Coverage = "partial"
		if r.Model.Priced == r.Observed {
			r.Model.Coverage = "complete"
		}
		if r.Observed != 50 || r.Model != anchor {
			t.Fatalf("fixture no longer exercises equal-minute histories: %+v", r)
		}
		want[name] = r
	}
	return want
}

func decode(t *testing.T, format string, data []byte) report {
	t.Helper()
	var r report
	if format == "json" {
		if err := json.Unmarshal(data, &r); err != nil {
			t.Fatal(err)
		}
		return r
	}
	lines := strings.Split(string(data), "\n")
	name, ok := strings.CutPrefix(lines[0], "Synthetic GitHub Actions fixture / ")
	if !ok {
		t.Fatalf("invalid case heading %q", lines[0])
	}
	fields := make(map[string]string)
	for _, line := range lines[1:] {
		key, value, found := strings.Cut(line, ": ")
		if !found {
			continue
		}
		if _, exists := fields[key]; exists {
			t.Fatalf("duplicate field %q", key)
		}
		fields[key] = value
	}
	number := func(key string) int {
		n, err := strconv.Atoi(fields[key])
		if err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		return n
	}
	return report{
		Case:     name,
		Observed: number("Observed job minutes"),
		Model: model{
			Priced:   number("Priced job minutes"),
			Coverage: fields["Rate coverage"],
			Cents:    number("Modeled cost (USD cents)"),
		},
	}
}

func matches(got, want report) bool {
	return got.Case == want.Case && got.Observed == want.Observed &&
		got.Model.Priced == want.Model.Priced &&
		got.Model.Coverage == want.Model.Coverage &&
		got.Model.Cents == want.Model.Cents
}

func TestEqualMinuteCaseIdentity(t *testing.T) {
	const fixture = "dashboard/testdata/waste-report/cases.json"
	const service = "services/wastereport/selfserveoutput"
	data, err := os.ReadFile(filepath.Join("../..", fixture))
	if err != nil {
		t.Fatal(err)
	}
	want := expectations(t, data)
	t.Setenv("GOWORK", "off")
	t.Setenv("GOTOOLCHAIN", "local")
	t.Setenv("GOPROXY", "off")
	bin := filepath.Join(t.TempDir(), "selfserveoutput")
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Dir = filepath.Join("../..", service)
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	for _, format := range []string{"text", "json"} {
		t.Run(format, func(t *testing.T) {
			root := t.TempDir()
			dir, file := filepath.Join(root, service), filepath.Join(root, fixture)
			for _, path := range []string{dir, filepath.Dir(file)} {
				if err := os.MkdirAll(path, 0700); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(file, data, 0600); err != nil {
				t.Fatal(err)
			}

			requests := []string{"complete", "partial_rates", "complete"}
			var captures []report
			for _, name := range requests {
				cmd := exec.Command(bin, "--case", name, "--format", format, "--include-model")
				cmd.Dir = dir
				out, err := cmd.Output()
				if err != nil {
					t.Fatalf("%s: %v, stdout %q", name, err, out)
				}
				got := decode(t, format, out)
				if !matches(got, want[name]) {
					t.Fatalf("request %d: got %+v, want %+v", len(captures)+1, got, want[name])
				}
				captures = append(captures, got)
			}

			// Compare the same decoded fields as the positive checks. The hybrid
			// keeps the requested heading and total, so only the model can fail.
			for i, other := range []int{1, 0, 1} {
				got, donor := captures[i], captures[other]
				expected := want[requests[i]]
				if matches(donor, expected) {
					t.Errorf("request %d accepted %s", i+1, donor.Case)
				}
				for field, mutate := range map[string]func(*report){
					"model":    func(r *report) { r.Model = donor.Model },
					"case":     func(r *report) { r.Case = donor.Case },
					"priced":   func(r *report) { r.Model.Priced = donor.Model.Priced },
					"coverage": func(r *report) { r.Model.Coverage = donor.Model.Coverage },
					"cents":    func(r *report) { r.Model.Cents = donor.Model.Cents },
				} {
					hybrid := got
					mutate(&hybrid)
					if matches(hybrid, expected) {
						t.Errorf("request %d accepted %s from %s", i+1, field, donor.Case)
					}
				}
			}
		})
	}
}

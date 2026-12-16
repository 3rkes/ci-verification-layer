package wastecaseidentity_test

import (
	"bytes"
	"encoding/json"
	"fmt"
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

// Scan member names before struct decoding can overwrite a conflicting value.
// RawMessage keeps nested objects intact for a separate scan of model fields.
func uniqueObject(data []byte) error {
	d := json.NewDecoder(bytes.NewReader(data))
	start, err := d.Token()
	if err != nil || start != json.Delim('{') {
		return fmt.Errorf("expected JSON object")
	}
	var names []string
	for d.More() {
		token, err := d.Token()
		if err != nil {
			return err
		}
		name, ok := token.(string)
		if !ok {
			return fmt.Errorf("expected member name")
		}
		for _, prior := range names {
			if strings.EqualFold(prior, name) {
				return fmt.Errorf("duplicate field %q", name)
			}
		}
		names = append(names, name)
		var raw json.RawMessage
		if err := d.Decode(&raw); err != nil {
			return err
		}
		if strings.EqualFold(name, "model_estimate") {
			if err := uniqueObject(raw); err != nil {
				return err
			}
		}
	}
	_, err = d.Token()
	return err
}

const heading = "Synthetic GitHub Actions fixture / "

func decode(format string, data []byte) (report, error) {
	var r report
	if format == "json" {
		if err := uniqueObject(data); err != nil {
			return report{}, err
		}
		err := json.Unmarshal(data, &r)
		return r, err
	}
	lines := strings.Split(string(data), "\n")
	name, ok := strings.CutPrefix(lines[0], heading)
	if !ok || name == "" {
		return report{}, fmt.Errorf("invalid case heading %q", lines[0])
	}
	fields := make(map[string]string)
	for _, line := range lines[1:] {
		if line == "" {
			continue
		}
		key, value, found := strings.Cut(line, ": ")
		if !found || strings.HasPrefix(strings.TrimSpace(line), heading) {
			return report{}, fmt.Errorf("unexpected report line %q", line)
		}
		if _, exists := fields[key]; exists {
			return report{}, fmt.Errorf("duplicate field %q", key)
		}
		fields[key] = value
	}
	r.Case = name
	r.Model.Coverage = fields["Rate coverage"]
	for key, dest := range map[string]*int{
		"Observed job minutes":     &r.Observed,
		"Priced job minutes":       &r.Model.Priced,
		"Modeled cost (USD cents)": &r.Model.Cents,
	} {
		n, err := strconv.Atoi(fields[key])
		if err != nil {
			return report{}, fmt.Errorf("%s: %w", key, err)
		}
		*dest = n
	}
	return r, nil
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
				got, err := decode(format, out)
				if err != nil {
					t.Fatalf("%s: %v", name, err)
				}
				if !matches(got, want[name]) {
					t.Fatalf("request %d: got %+v, want %+v", len(captures)+1, got, want[name])
				}
				if len(captures) == 0 {
					checkAmbiguity(t, format, out, want[name])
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

// Insert the conflicting member first, so last-value-wins would look correct.
func checkAmbiguity(t *testing.T, format string, original []byte, want report) {
	t.Helper()
	base := string(original)
	if format == "json" {
		var buf bytes.Buffer
		if err := json.Compact(&buf, original); err != nil {
			t.Fatal(err)
		}
		base = buf.String()
	}
	t.Run("valid_original", func(t *testing.T) {
		got, err := decode(format, []byte(base))
		if err != nil || !matches(got, want) {
			t.Fatalf("original: %+v, %v", got, err)
		}
	})
	reject := func(name, anchor, extra string) {
		t.Run(name, func(t *testing.T) {
			if strings.Count(base, anchor) != 1 {
				t.Fatalf("expected one %q", anchor)
			}
			bad := []byte(strings.Replace(base, anchor, extra+anchor, 1))
			if format == "json" && !json.Valid(bad) {
				t.Fatal("control is not syntactically valid JSON")
			}
			if _, err := decode(format, bad); err == nil {
				t.Fatal("accepted ambiguous report")
			}
		})
	}
	if format == "json" {
		reject("duplicate_case", `"case":`, `"case":"partial_rates",`)
		reject("duplicate_observed", `"observed_job_minutes":`, `"observed_job_minutes":20,`)
		reject("duplicate_model", `"model_estimate":`, `"model_estimate":{"cost_cents":60},`)
		reject("duplicate_priced", `"priced_job_minutes":`, `"priced_job_minutes":20,`)
		reject("duplicate_coverage", `"coverage":`, `"coverage":"partial",`)
		reject("duplicate_cents", `"cost_cents":`, `"cost_cents":60,`)
		return
	}
	reject("conflicting_heading", "Observed job minutes:", heading+"partial_rates\n")
	reject("repeated_heading", "Observed job minutes:", heading+"complete\n")
	reject("duplicate_observed", "Observed job minutes:", "Observed job minutes: 20\n")
	reject("duplicate_priced", "Priced job minutes:", "Priced job minutes: 20\n")
	reject("duplicate_coverage", "Rate coverage:", "Rate coverage: partial\n")
	reject("duplicate_cents", "Modeled cost (USD cents):", "Modeled cost (USD cents): 60\n")
}

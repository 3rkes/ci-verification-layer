package main

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func rated(minutes, rate int) change {
	return change{Minutes: &minutes, Rate: &rate}
}

func TestExactTotals(t *testing.T) {
	max := math.MaxInt
	unrated := change{Minutes: &max}
	for _, tc := range []struct {
		name     string
		rows     []change
		total    int
		priced   int
		coverage string
		cost     string
	}{
		{"minutes", []change{rated(max-1, 0), rated(1, 0)}, max, max, "complete", "0"},
		{"product", []change{rated(1, max)}, 1, 1, "complete", strconv.Itoa(max)},
		{"sum", []change{rated(2, max/2), rated(1, 1)}, 3, 3, "complete", strconv.Itoa(max)},
		{"missing rate", []change{unrated}, max, 0, "partial", "unknown"},
		{"zero rate", []change{rated(max, 0)}, max, max, "complete", "0"},
		{"zero minutes", []change{rated(0, max)}, 0, 0, "complete", "0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, err := withTotals(report{Model: &estimate{}}, tc.rows)
			if err != nil {
				t.Fatal(err)
			}
			if number(r.Minutes) != strconv.Itoa(tc.total) || number(r.Model.Priced) != strconv.Itoa(tc.priced) ||
				r.Model.Coverage != tc.coverage || number(r.Model.Cost) != tc.cost {
				t.Fatal(human(r))
			}
		})
	}
}

func TestOverflowBeforeRendering(t *testing.T) {
	max := math.MaxInt
	for _, tc := range []struct {
		name    string
		rows    []change
		offWant string
	}{
		{"minutes", []change{rated(max, 0), rated(1, 0)}, ""},
		{"product", []change{rated(2, max/2+1)}, "2"},
		{"sum", []change{rated(2, max/2), rated(1, 2)}, "3"},
		{"missing minutes", []change{{}}, ""},
		{"negative minutes", []change{rated(-1, 1)}, ""},
		{"negative rate", []change{rated(1, -1)}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := json.Marshal(map[string]map[string][]change{"complete": {"changes": tc.rows}})
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "cases.json")
			if err := os.WriteFile(path, data, 0600); err != nil {
				t.Fatal(err)
			}
			for _, format := range []string{"text", "json"} {
				for _, model := range []bool{false, true} {
					args := []string{"--format", format}
					if model {
						args = append(args, "--include-model")
					}
					var out bytes.Buffer
					err := runWithCases(args, &out, path)
					if model || tc.offWant == "" {
						if err == nil || out.Len() != 0 {
							t.Errorf("%v: err=%v output=%q", args, err, out.String())
						}
						continue
					}
					want := "Observed job minutes: " + tc.offWant + "\n"
					if format == "json" {
						want = `"observed_job_minutes": ` + tc.offWant + ","
					}
					if err != nil || !strings.Contains(out.String(), want) || strings.Contains(strings.ToLower(out.String()), "model") {
						t.Errorf("%v: err=%v output=%q", args, err, out.String())
					}
				}
			}
		})
	}
}

func TestCompleteRunTotals(t *testing.T) {
	for _, format := range []string{"text", "json"} {
		var out bytes.Buffer
		if err := run([]string{"--case", "complete", "--format", format, "--include-model"}, &out); err != nil {
			t.Fatal(err)
		}
		if format == "json" {
			var r report
			if err := json.Unmarshal(out.Bytes(), &r); err != nil {
				t.Fatal(err)
			}
			if number(r.Minutes) != "50" || r.Model == nil || number(r.Model.Priced) != "50" || number(r.Model.Cost) != "120" {
				t.Fatal(out.String())
			}
			continue
		}
		for _, line := range []string{"Observed job minutes: 50", "Priced job minutes: 50", "Modeled cost (USD cents): 120"} {
			if !strings.Contains(out.String(), line+"\n") {
				t.Errorf("missing %q in %s", line, out.String())
			}
		}
	}
}

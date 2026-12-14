package exportprovenancefixture

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
)

type row struct {
	RunID   string `json:"run_id"`
	JobID   string `json:"job_id"`
	Minutes *int   `json:"runner_minutes,omitempty"`
	Modeled *int   `json:"modeled_cost_units,omitempty"`
	Missing string `json:"missing_reason,omitempty"`
}

type sample struct {
	Cutoff  string `json:"as_of_utc"`
	Rows    []row  `json:"rows"`
	Partial int    `json:"partial_runner_minutes"`
}

func orderedSample() sample {
	minutes, modeled := 12, 3
	return sample{"2026-12-01T00:00:00Z", []row{
		{RunID: "fake-run-2", JobID: "fake-job-9", Minutes: &minutes, Modeled: &modeled},
		{RunID: "fake-run-1", JobID: "fake-job-4", Missing: "duration unavailable"},
		{RunID: "fake-run-1", JobID: "fake-job-8", Missing: "source deleted"},
	}, minutes}
}

func (s sample) plainText() string {
	var out strings.Builder
	fmt.Fprintf(&out, "As of UTC: %s\n", s.Cutoff)
	for _, r := range s.Rows {
		fmt.Fprintf(&out, "%s / %s | ", r.RunID, r.JobID)
		if r.Missing != "" {
			fmt.Fprintf(&out, "missing: %s\n", r.Missing)
		} else {
			fmt.Fprintf(&out, "runner minutes: %d | modeled cost units: %d\n", *r.Minutes, *r.Modeled)
		}
	}
	fmt.Fprintf(&out, "Partial runner minutes: %d\n", s.Partial)
	return out.String()
}

func TestExportFixtures(t *testing.T) {
	want := orderedSample()
	encoded, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		want string
	}{{"report.json", string(encoded)}, {"report.txt", want.plainText()}} {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := os.ReadFile("testdata/" + tc.name)
			if err != nil {
				t.Fatal(err)
			}
			if tc.name == "report.json" {
				var compact bytes.Buffer
				if err := json.Compact(&compact, raw); err != nil {
					t.Fatal(err)
				}
				raw = compact.Bytes()
			}
			if string(raw) != tc.want {
				t.Errorf("fixture differs from ordered sample\nwant %s\ngot  %s", tc.want, raw)
			}
		})
	}
}

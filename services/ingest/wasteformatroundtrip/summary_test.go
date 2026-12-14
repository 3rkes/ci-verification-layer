package wasteformatroundtrip

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
	"time"
)

type job struct {
	Run string `json:"run_id"`
	ID  string `json:"job_id"`
}

type summary struct {
	Repo    string `json:"repository_id"`
	Start   string `json:"start_inclusive"`
	End     string `json:"end_exclusive"`
	Jobs    []job  `json:"jobs"`
	Minutes int    `json:"total_minutes"`
}

// The request and ledger are authored independently of the displayed summary.
func expected() summary {
	start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)
	want := summary{Repo: "00042", Start: start.Format(time.RFC3339), End: end.Format(time.RFC3339)}
	for _, obs := range []struct {
		repo    string
		job     job
		at      time.Time
		minutes int
	}{
		{"00042", job{"1", "2"}, start.Add(-time.Second), 7},
		{"00042", job{"9007199254740993", "00071"}, start, 4},
		{"00042", job{"9007199254740992", "00072"}, end.Add(-time.Second), 5},
		{"00042", job{"3", "4"}, end, 8},
		{"42", job{"5", "6"}, start, 9},
	} {
		if obs.repo == want.Repo && !obs.at.Before(start) && obs.at.Before(end) {
			want.Jobs = append(want.Jobs, obs.job)
			want.Minutes += obs.minutes
		}
	}
	return want
}

func certified(data []byte, want summary) bool {
	var got summary
	return json.Unmarshal(data, &got) == nil && got.Repo == want.Repo &&
		got.Start == want.Start && got.End == want.End &&
		slices.Equal(got.Jobs, want.Jobs) && got.Minutes == want.Minutes
}

func roundTrip(t *testing.T) []byte {
	t.Helper()
	input, err := os.ReadFile("testdata/summary.json")
	if err != nil {
		t.Fatal(err)
	}
	var report summary
	if err := json.Unmarshal(input, &report); err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestExactSummaryRoundTrip(t *testing.T) {
	out := roundTrip(t)
	if !certified(out, expected()) {
		t.Fatalf("unverified fixture summary: %s", out)
	}
	t.Logf("fictional summary: %s", out)
}

func TestIdenticalTotalsRequireExactScopeAndIDs(t *testing.T) {
	out := roundTrip(t)
	want := expected()
	for _, tc := range []struct {
		name   string
		change func(map[string]json.RawMessage)
	}{
		{"numeric_repository_id", func(m map[string]json.RawMessage) { m["repository_id"] = json.RawMessage("42") }},
		{"numeric_run_id", func(m map[string]json.RawMessage) {
			m["jobs"] = json.RawMessage(`[{"run_id":9007199254740993,"job_id":"00071"},{"run_id":"9007199254740992","job_id":"00072"}]`)
		}},
		{"lost_job_id_padding", func(m map[string]json.RawMessage) {
			m["jobs"] = json.RawMessage(`[{"run_id":"9007199254740993","job_id":"71"},{"run_id":"9007199254740992","job_id":"00072"}]`)
		}},
		{"shifted_window", func(m map[string]json.RawMessage) {
			m["start_inclusive"] = json.RawMessage(`"2026-11-02T00:00:00Z"`)
			m["end_exclusive"] = json.RawMessage(`"2026-12-02T00:00:00Z"`)
		}},
		{"missing_start", func(m map[string]json.RawMessage) { delete(m, "start_inclusive") }},
		{"missing_end", func(m map[string]json.RawMessage) { delete(m, "end_exclusive") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var fields map[string]json.RawMessage
			if err := json.Unmarshal(out, &fields); err != nil {
				t.Fatal(err)
			}
			tc.change(fields)
			bad, err := json.Marshal(fields)
			if err != nil {
				t.Fatal(err)
			}
			if string(fields["total_minutes"]) != "9" || certified(bad, want) {
				t.Fatalf("expected unverified nine-minute summary: %s", bad)
			}
		})
	}
}

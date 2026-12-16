package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestAccountingPartialEdgeDates(t *testing.T) {
	window := scope{Repo: "synthetic", From: "2028-02-01T12:00:00Z", To: "2028-03-02T12:00:00Z"}
	start, end := "2028-02-29T09:00:00Z", "2028-02-29T09:01:00Z"
	h := history{
		scope: window,
		Jobs: []job{{
			identity: identity{Repo: window.Repo, Run: "run", Attempt: "1", Job: "leap"},
			Workflow: "ci", Runner: "linux", Status: "completed", Start: &start, End: &end,
		}},
		Coverage: make(map[string]string),
	}
	// The 30-day interval touches 31 UTC dates because both edges are at noon.
	for day := 1; day <= 31; day++ {
		date := time.Date(2028, time.February, day, 0, 0, 0, 0, time.UTC)
		h.Coverage[date.Format(time.DateOnly)] = "complete"
	}

	dir := t.TempDir()
	args := []string{filepath.Join(dir, "history.json"), filepath.Join(dir, "allocations.json")}
	write := func(path string, snapshot any) {
		t.Helper()
		data, err := json.Marshal(snapshot)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(args[1], allocations{scope: window, Jobs: []allocation{}})
	check := func(wantFull string, wantGaps map[string]string) {
		t.Helper()
		write(args[0], h)
		var out bytes.Buffer
		if err := run(args, &out); err != nil {
			t.Fatal(err)
		}
		var got struct {
			Minutes  map[string]string `json:"observed_minutes"`
			Measured int               `json:"measured_jobs"`
			Full     json.RawMessage   `json:"full_window_minutes"`
			Gaps     map[string]string `json:"incomplete_days"`
		}
		if err := json.Unmarshal(out.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if got.Measured != 1 || got.Minutes["observed"] != "1" ||
			string(got.Full) != wantFull || !reflect.DeepEqual(got.Gaps, wantGaps) {
			t.Fatalf("want one measured minute, full=%s, gaps=%v, got %s", wantFull, wantGaps, out.String())
		}
	}

	check(`"1"`, map[string]string{})
	delete(h.Coverage, "2028-02-01")
	h.Coverage["2028-03-02"] = "partial"
	check("null", map[string]string{"2028-02-01": "missing", "2028-03-02": "partial"})

	h.Coverage["2028-03-03"] = "complete"
	write(args[0], h)
	var out bytes.Buffer
	if err := run(args, &out); err == nil || out.Len() != 0 {
		t.Fatalf("March 3 coverage must fail without output, got err=%v output=%q", err, out.String())
	}
}

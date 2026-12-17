package main

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
	"time"
)

func TestFixtureSnapshot(t *testing.T) {
	r, err := report()
	if err != nil {
		t.Fatal(err)
	}
	got, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("testdata/expected.json")
	if err != nil {
		t.Fatal(err)
	}
	var actual, expected any
	if err := json.Unmarshal(got, &actual); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(want, &expected); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(expected, actual) {
		t.Fatalf("got %s\nwant %s", got, want)
	}
}

func TestCompleteEmptyWindow(t *testing.T) {
	got := summarize(window{}, []page{{State: "complete"}})
	if got.WindowJobs == nil || *got.WindowJobs != 0 || got.WindowRuns == nil || *got.WindowRuns != 0 {
		t.Fatalf("expected known zero denominators: %+v", got)
	}
}

func TestCompleteWithOutstandingCursor(t *testing.T) {
	start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	w := window{"r", start, start.Add(time.Hour)}
	cursor := "next"
	for _, tc := range []struct {
		name    string
		rows    []record
		runs    int
		unknown int
	}{
		{"empty", nil, 0, 0},
		{"retry", []record{
			{"r", "run", "1", "build", "completed", &start, &start},
			{"r", "run", "1", "test", "completed", &start, nil},
			{"r", "run", "2", "test", "completed", &start, &start},
		}, 2, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			first := page{State: "complete", Cursor: &cursor, Records: tc.rows}
			got := summarize(w, []page{first})
			if got.State != "more" || got.WindowRuns != nil || got.WindowJobs != nil ||
				got.Runs != tc.runs || got.Jobs != len(tc.rows) || got.UnknownDuration != tc.unknown {
				t.Fatalf("outstanding cursor: %+v", got)
			}

			got = summarize(w, []page{first, {State: "complete"}})
			if got.State != "complete" || got.WindowRuns == nil || *got.WindowRuns != tc.runs ||
				got.WindowJobs == nil || *got.WindowJobs != len(tc.rows) || got.UnknownDuration != tc.unknown {
				t.Fatalf("after final page: %+v", got)
			}
		})
	}
}

func TestMeasuredZero(t *testing.T) {
	start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	w := window{"r", start, start.Add(time.Hour)}
	row := record{"r", "run", "first", "job", "completed", &start, &start}
	got := summarize(w, []page{{State: "complete", Records: []record{row}}})
	if got.Jobs != 1 || got.UnknownDuration != 0 {
		t.Fatalf("expected one measured job: %+v", got)
	}
}

func TestUnknownWindowMembership(t *testing.T) {
	start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	w := window{"r", start, start.Add(time.Hour)}
	for _, stamp := range []string{"null", `"invalid"`, `42`, `"0001-01-01T00:00:00Z"`} {
		var p page
		if err := json.Unmarshal([]byte(`{"state":"more","records":[{"repo_id":"r","run_id":"u","run_attempt_id":"1","job_id":"j","status":"completed","started_at":`+stamp+`}]}`), &p); err != nil {
			t.Fatal(err)
		}
		for _, withKnown := range []bool{false, true} {
			last := page{State: "complete"}
			want := 0
			if withKnown {
				want = 1
				last.Records = []record{{"r", "known", "1", "job", "completed", &start, nil}}
			}
			got := summarize(w, []page{p, last})
			if got.State != "partial" || got.Reason == nil || *got.Reason != "unknown_start" || got.WindowJobs != nil || got.WindowRuns != nil ||
				got.Runs != want || got.Jobs != want || got.MissingTests != want || got.UncertainAgent != want || got.UnknownDuration != want {
				t.Errorf("start %s, known job %t: %+v", stamp, withKnown, got)
			}
		}
	}
}

func TestVerifiedEmptyWithExcludedCandidates(t *testing.T) {
	start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	w := window{"r", start, start.Add(time.Hour)}
	rows := []record{
		{Repo: "other", Status: "completed"},
		{Repo: "r", Status: "not_run"},
		{Repo: "r", Run: "old", Status: "completed"},
		{Repo: "r", Run: "old", Status: "completed", Start: &w.To},
	}
	got := summarize(w, []page{{State: "complete", Records: rows}})
	if got.State != "complete" || got.Reason != nil || got.WindowJobs == nil || *got.WindowJobs != 0 || got.WindowRuns == nil || *got.WindowRuns != 0 {
		t.Fatalf("expected verified empty: %+v", got)
	}
}

func TestCompatibleRedelivery(t *testing.T) {
	start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	w := window{"r", start, start.Add(time.Hour)}
	first := record{"r", "run", "1", "job", "running", &start, nil}
	terminal := record{"r", "run", "1", "job", "completed", nil, &start}
	for _, pair := range [][]record{{first, terminal}, {terminal, first}} {
		got := summarize(w, []page{{State: "more", Records: pair[:1]}, {State: "complete", Records: pair[1:]}})
		if got.State != "complete" || got.WindowRuns == nil || *got.WindowRuns != 1 || got.WindowJobs == nil || *got.WindowJobs != 1 || got.Jobs != 1 || got.Runs != 1 || got.UnknownDuration != 0 {
			t.Fatalf("expected one measured execution: %+v", got)
		}
	}
}

func TestConflictingStartsAcrossMidnight(t *testing.T) {
	midnight := time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC)
	before, after := midnight.Add(-time.Minute), midnight.Add(time.Minute)
	first := record{"r", "conflict", "1", "job", "completed", &before, nil}
	second := first
	second.Start = &after
	for _, w := range []window{{"r", midnight.Add(-24 * time.Hour), midnight}, {"r", midnight, midnight.Add(24 * time.Hour)}} {
		known := record{"r", "known", "1", "job", "completed", &w.From, &w.From}
		for _, pair := range [][]record{{first, second}, {second, first}} {
			got := summarize(w, []page{{State: "more", Records: pair[:1]}, {State: "complete", Records: []record{pair[1], known}}})
			if got.State != "partial" || got.WindowRuns != nil || got.WindowJobs != nil || got.Runs != 1 || got.Jobs != 1 || got.UnknownDuration != 0 || got.MissingTests != 1 || got.UncertainAgent != 1 {
				t.Fatalf("window starting %s: %+v", w.From, got)
			}
		}
	}
}

func TestMalformedEndRetainsObservedJobs(t *testing.T) {
	start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	w := window{"r", start, start.Add(time.Hour)}
	const prefix = `{"state":"complete","records":[
		{"repo_id":"r","run_id":"run","run_attempt_id":"1","job_id":"test","status":"completed",
		 "started_at":"2026-11-01T00:00:00Z","ended_at":"2026-11-01T00:01:00Z"},
		{"repo_id":"r","run_id":"run","run_attempt_id":"2","job_id":"test","status":"completed",
		 "started_at":"2026-11-01T00:02:00Z","ended_at":`
	for _, end := range []string{`"invalid"`, `42`, `null`} {
		var p page
		if err := json.Unmarshal([]byte(prefix+end+`}]}`), &p); err != nil {
			t.Fatalf("end %s: %v", end, err)
		}
		got := summarize(w, []page{p})
		if got.State != "complete" || got.Reason != nil || got.Runs != 2 || got.Jobs != 2 ||
			got.UnknownDuration != 1 || got.WindowRuns == nil || *got.WindowRuns != 2 ||
			got.WindowJobs == nil || *got.WindowJobs != 2 {
			t.Errorf("end %s: %+v", end, got)
		}
	}
	var p page
	if err := json.Unmarshal([]byte(prefix+`}]}`), &p); err == nil {
		t.Error("accepted invalid JSON with no end value")
	}
}

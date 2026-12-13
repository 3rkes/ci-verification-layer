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

func TestMeasuredZero(t *testing.T) {
	start := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	w := window{"r", start, start.Add(time.Hour)}
	row := record{"r", "run", "first", "job", "completed", &start, &start}
	got := summarize(w, []page{{State: "complete", Records: []record{row}}})
	if got.Jobs != 1 || got.UnknownDuration != 0 {
		t.Fatalf("expected one measured job: %+v", got)
	}
}

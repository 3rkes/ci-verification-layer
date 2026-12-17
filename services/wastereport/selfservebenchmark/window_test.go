package main

import (
	"encoding/json"
	"testing"
	"time"
)

func TestBenchmarkWindow(t *testing.T) {
	from := time.Date(2026, time.February, 12, 13, 27, 8, 123, time.UTC)
	to := from.Add(30 * 24 * time.Hour)
	w := window{From: from, To: to}

	reject := func(t *testing.T, bounds window, pages [][]job) {
		t.Helper()
		b, _, err := run(bounds, pages, 2, acquisitionBudget, false, tick())
		if err == nil || b != nil {
			t.Fatalf("expected error without report, got %v and %s", err, b)
		}
	}
	t.Run("invalid bounds", func(t *testing.T) {
		var zero time.Time
		for _, bounds := range []window{
			{}, {zero, zero.Add(30 * 24 * time.Hour)}, {zero.Add(-30 * 24 * time.Hour), zero},
			{to, from}, {from, to.Add(-time.Nanosecond)}, {from, to.Add(time.Nanosecond)},
		} {
			reject(t, bounds, nil)
		}
	})

	completed := func(id, attempt string, start time.Time, duration time.Duration) job {
		return job{
			Repo: "repo", Workflow: "workflow", Run: "run", Attempt: attempt, Job: id,
			Status: "completed", Start: start, End: start.Add(duration),
		}
	}
	before := completed("early", "1", from.Add(-time.Nanosecond), time.Second)
	first := completed("build", "1", from, 61*time.Second)
	retry := completed("build", "2", to.Add(-time.Second), 2*time.Second)
	after := completed("late", "1", to, time.Second)
	missing := first
	missing.Job, missing.Start = "unknown", time.Time{}
	conflict := completed("build", "1", to, 61*time.Second)
	t.Run("conflict across pages", func(t *testing.T) {
		reject(t, w, [][]job{{first}, {conflict}})
		reject(t, w, [][]job{{conflict}, {first}})
	})

	pages := [][]job{{before, first}, {first, retry, after}}
	for _, tc := range []struct {
		name       string
		pages      [][]job
		limit      int
		budget     time.Duration
		calls      int
		coverage   string
		distinct   int
		unmeasured int
		subtotal   string
		full       string
	}{
		{"boundaries", pages, 2, acquisitionBudget, 2, "complete", 2, 0, "63", "63"},
		{"reverse", [][]job{{after, retry, first}, {first, before}}, 2, acquisitionBudget, 2, "complete", 2, 0, "63", "63"},
		{"outside", [][]job{{before, after}}, 2, acquisitionBudget, 1, "complete", 0, 0, "0", "0"},
		{"missing start", [][]job{{before, first, missing}}, 2, acquisitionBudget, 1, "complete", 2, 1, "61", "null"},
		{"capped", pages, 1, acquisitionBudget, 1, "call_limit", 1, 0, "61", "null"},
		{"late", pages, 2, 4 * time.Nanosecond, 2, "timeout", 1, 0, "61", "null"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, times, err := run(w, tc.pages, tc.limit, tc.budget, false, tick())
			if err != nil {
				t.Fatal(err)
			}
			if times.Acquisition < 1 || times.Compute != 1 || times.Render != 1 ||
				times.EndToEnd != times.Acquisition+times.Compute+times.Render {
				t.Fatalf("unexpected phase timing: %+v", times)
			}
			var got struct {
				From       time.Time       `json:"from_utc"`
				To         time.Time       `json:"to_utc"`
				Calls      int             `json:"calls"`
				Coverage   string          `json:"coverage"`
				Distinct   int             `json:"acquired_distinct_jobs"`
				Unmeasured int             `json:"acquired_unmeasured_jobs"`
				Subtotal   json.RawMessage `json:"measured_subtotal_seconds"`
				Full       json.RawMessage `json:"full_window_seconds"`
			}
			if err := json.Unmarshal(b, &got); err != nil {
				t.Fatal(err)
			}
			if got.From != from || got.To != to || got.Calls != tc.calls || got.Coverage != tc.coverage ||
				got.Distinct != tc.distinct || got.Unmeasured != tc.unmeasured ||
				string(got.Subtotal) != tc.subtotal || string(got.Full) != tc.full {
				t.Fatalf("unexpected report: %s", b)
			}
		})
	}
}

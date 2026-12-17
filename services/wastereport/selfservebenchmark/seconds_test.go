package main

import (
	"encoding/json"
	"testing"
	"time"
)

func TestBenchmarkExactSeconds(t *testing.T) {
	start := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	w := window{From: start, To: start.AddDate(0, 0, days)}
	completed := func(id string, from, to time.Time) job {
		return job{Job: id, Status: "completed", Start: from, End: to}
	}
	short := completed("short", start, start.Add(750*time.Millisecond))
	long := completed("long", start, start.Add(1250*time.Millisecond))
	peer := completed("peer", start, start.Add(61*time.Second))
	first, second := []job{short, peer}, []job{short, long}

	check := func(t *testing.T, pages [][]job, limit int, coverage string, calls, distinct, unknown int, subtotal, full string) {
		t.Helper()
		data, _, err := run(w, pages, limit, acquisitionBudget, false, tick())
		if err != nil {
			t.Fatal(err)
		}
		var got struct {
			Coverage  string          `json:"coverage"`
			Calls     int             `json:"calls"`
			Distinct  int             `json:"acquired_distinct_jobs"`
			Unknown   int             `json:"acquired_unmeasured_jobs"`
			Subtotal  json.RawMessage `json:"measured_subtotal_seconds"`
			Full      json.RawMessage `json:"full_window_seconds"`
		}
		if err := json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		if got.Coverage != coverage || got.Calls != calls || got.Distinct != distinct ||
			got.Unknown != unknown || string(got.Subtotal) != subtotal || string(got.Full) != full {
			t.Fatalf("unexpected benchmark report: %s", data)
		}
	}

	t.Run("fractions remain unmeasured per job", func(t *testing.T) {
		check(t, [][]job{{short}}, 1, "complete", 1, 1, 1, "null", "null")
		check(t, [][]job{first, second}, 2, "complete", 2, 3, 2, "61", "null")
		check(t, [][]job{second, first}, 2, "complete", 2, 3, 2, "61", "null")
	})

	t.Run("only accepted pages count", func(t *testing.T) {
		check(t, [][]job{first, second}, 1, "call_limit", 1, 2, 1, "61", "null")
		check(t, [][]job{{peer}, second}, 1, "call_limit", 1, 1, 0, "61", "null")
	})

	t.Run("whole spans for in-window starts", func(t *testing.T) {
		offset := start.Add(750 * time.Millisecond)
		rows := []job{
			completed("two", offset, offset.Add(2*time.Second)),
			completed("zero", start, start),
			completed("centuries", start, start.AddDate(400, 0, 0)),
			completed("outside", w.To, w.To.Add(time.Second)),
		}
		check(t, [][]job{rows}, 1, "complete", 1, 3, 0, "12622780802", "12622780802")
	})

	for _, bad := range []job{
		completed("reversed", start, start.Add(-time.Second)),
		completed("missing start", time.Time{}, start),
		completed("missing end", start, time.Time{}),
	} {
		t.Run(bad.Job, func(t *testing.T) {
			check(t, [][]job{{bad, peer}}, 1, "complete", 1, 2, 1, "61", "null")
		})
	}

	t.Run("conflicting fraction", func(t *testing.T) {
		changed := short
		changed.End = changed.End.Add(time.Nanosecond)
		data, _, err := run(w, [][]job{first, {changed}}, 2, acquisitionBudget, false, tick())
		if err == nil || len(data) != 0 {
			t.Fatalf("conflict returned %s, error %v", data, err)
		}
	})
}

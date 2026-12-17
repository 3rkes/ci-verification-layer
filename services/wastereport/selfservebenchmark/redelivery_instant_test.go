package main

import (
	"testing"
	"time"
)

func TestBenchmarkRedeliveryInstant(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	w := window{From: from, To: from.Add(days * 24 * time.Hour)}
	start := from.Add(123 * time.Millisecond)
	row := job{Job: "measured", Status: "completed", Start: start, End: start.Add(7 * time.Second)}
	zone := time.FixedZone("west", -7*60*60)
	offset := row
	offset.Start, offset.End = row.Start.In(zone), row.End.In(zone)

	for _, pair := range [][2]job{{row, offset}, {offset, row}} {
		pages := [][]job{{pair[0]}, {pair[1]}}
		r := result(t, w, pages, 2, acquisitionBudget, false)
		if r.Calls != 2 || r.Coverage != "complete" || r.Distinct != 1 || r.Unmeasured != 0 ||
			r.Subtotal == nil || *r.Subtotal != 7 || r.Full == nil || *r.Full != 7 {
			t.Fatalf("measured redelivery: %+v", r)
		}

		for i, delivery := range pair {
			delivery.Job = "fractional"
			delivery.End = delivery.End.Add(time.Nanosecond)
			pages[i] = append(pages[i], delivery)
		}
		r = result(t, w, pages, 2, acquisitionBudget, false)
		if r.Calls != 2 || r.Distinct != 2 || r.Unmeasured != 1 ||
			r.Subtotal == nil || *r.Subtotal != 7 || r.Full != nil {
			t.Fatalf("fractional redelivery: %+v", r)
		}
	}
}

func TestBenchmarkRedeliveryConflict(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	w := window{From: from, To: from.Add(days * 24 * time.Hour)}
	row := job{Job: "job", Status: "completed", Start: from, End: from.Add(time.Minute)}
	for name, change := range map[string]func(*job){
		"start":    func(j *job) { j.Start = j.Start.Add(-time.Nanosecond) },
		"end":      func(j *job) { j.End = j.End.Add(time.Nanosecond) },
		"status":   func(j *job) { j.Status = "cancelled" },
		"workflow": func(j *job) { j.Workflow = "other" },
		"category": func(j *job) { j.Category = "other" },
	} {
		t.Run(name, func(t *testing.T) {
			other := row
			change(&other)
			for _, pages := range [][][]job{{{row}, {other}}, {{other}, {row}}} {
				out, _, err := run(w, pages, 2, acquisitionBudget, false, tick())
				if err == nil || len(out) != 0 {
					t.Fatalf("expected conflict without report, got %q, %v", out, err)
				}
			}
		})
	}
}

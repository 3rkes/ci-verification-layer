package main

import (
	"encoding/json"
	"testing"
	"time"
)

func dataset(t *testing.T) (window, [][]job) {
	t.Helper()
	w, pages, err := fixture()
	if err != nil { t.Fatal(err) }
	return w, pages
}

// Each clock read advances one nanosecond so deadline edges never require sleeps.
func tick() func() time.Time {
	n := time.Unix(0, 0)
	return func() time.Time {
		n = n.Add(time.Nanosecond)
		return n
	}
}

func result(t *testing.T, w window, pages [][]job, limit int, budget time.Duration, truncated bool) report {
	t.Helper()
	b, times, err := run(w, pages, limit, budget, truncated, tick())
	if err != nil { t.Fatal(err) }
	if times.Compute != 1 || times.Render != 1 || times.Acquisition < 1 ||
		times.EndToEnd != times.Acquisition+times.Compute+times.Render {
		t.Fatalf("unexpected phase timing: %+v", times)
	}
	var r report
	if err := json.Unmarshal(b, &r); err != nil { t.Fatal(err) }
	if r.Evidence != "synthetic" || r.window != w { t.Fatalf("report provenance: %s", b) }
	return r
}

func TestThirtyDayCohort(t *testing.T) {
	w, pages := dataset(t)
	if len(pages) != 30 { t.Fatal(len(pages)) }
	for i, p := range pages {
		if len(p) != 80 { t.Fatalf("day %d: %d rows", i, len(p)) }
		for _, row := range p {
			if row.Start.Format(time.DateOnly) != w.From.AddDate(0, 0, i).Format(time.DateOnly) {
				t.Fatalf("wrong start day %d: %v", i, row.Start)
			}
		}
	}
	r := result(t, w, pages, 30, acquisitionBudget, false)
	if r.Coverage != "complete" || r.Calls != 30 || r.Distinct != 1920 || r.Unmeasured != 960 ||
		r.Subtotal == nil || *r.Subtotal != 30240 || r.Full != nil { t.Fatalf("%+v", r) }
}

func TestBoundedAcquisition(t *testing.T) {
	w, pages := dataset(t)
	for _, tc := range []struct{
		name string
		pages [][]job
		limit int
		budget time.Duration
		truncated bool
		calls int
		reason string
	}{
		{"call cap", pages, 1, acquisitionBudget, false, 1, "call_limit"},
		{"partial source", pages[:1], 30, acquisitionBudget, true, 1, "truncated"},
		{"second page arrives at deadline", pages, 30, 4, false, 2, "timeout"},
		{"oversized second page", [][]job{pages[0], make([]job, 101)}, 30, acquisitionBudget, false, 2, "truncated"},
	} {
		t.Run(tc.name, func(t *testing.T){
			r := result(t, w, tc.pages, tc.limit, tc.budget, tc.truncated)
			if r.Calls != tc.calls || r.Coverage != tc.reason || r.Full != nil ||
				r.Subtotal == nil || *r.Subtotal != 1008 || r.Distinct != 64 { t.Fatalf("%+v", r) }
		})
	}
}

func TestUnknownAndMeasuredZero(t *testing.T) {
	w, pages := dataset(t)
	for _, r := range []report{
		result(t, w, nil, 30, acquisitionBudget, true),
		result(t, w, pages, 30, -1, false),
		result(t, w, [][]job{{{Status:"completed"}}}, 30, acquisitionBudget, false),
	} {
		if r.Subtotal != nil || r.Full != nil { t.Fatalf("unknown evidence: %+v", r) }
	}
	zero := pages[0][0]
	zero.End = zero.Start
	for _, p := range [][][]job{nil, {{zero}}} {
		r := result(t, w, p, 30, acquisitionBudget, false)
		if r.Subtotal == nil || *r.Subtotal != 0 || r.Full == nil || *r.Full != 0 { t.Fatalf("%+v", r) }
	}
}

func TestConflictingRedelivery(t *testing.T) {
	w, pages := dataset(t)
	row := pages[0][0]
	changed := row
	changed.Category = "unknown"
	b, _, err := run(w, [][]job{{row, changed}}, 30, acquisitionBudget, false, tick())
	if err == nil || b != nil { t.Fatal("conflicting observations produced a report") }
}

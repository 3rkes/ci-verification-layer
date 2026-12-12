package wastereport

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"os"
	"testing"
	"time"
)

type testReader func(context.Context, Request) (Page, error)

func (f testReader) ListJobAttempts(c context.Context, q Request) (Page, error) { return f(c, q) }
func rows(jobs ...Job) testReader {
	return func(context.Context, Request) (Page, error) { return Page{Records: jobs, State: "complete"}, nil }
}

func reportWindow() Window {
	return RecentWindow(time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC))
}

func jobAt(id string, run time.Time, elapsed time.Duration) Job {
	return Job{
		JobKey:      JobKey{RepoID: "fixture", RunID: id, Attempt: "1", JobID: "test"},
		WorkflowID:  "workflow",
		StartedAt:   run,
		CompletedAt: run.Add(elapsed),
		State:       Completed,
		RunnerClass: "linux",
	}
}

func TestHandCheckedHistory(t *testing.T) {
	b, err := os.ReadFile("testdata/hand_checked.json")
	if err != nil {
		t.Fatal(err)
	}
	var jobs []Job
	if err := json.Unmarshal(b, &jobs); err != nil {
		t.Fatal(err)
	}
	rates := &RateTable{Currency: "USD", Version: "fixture-v1", MicrosPerMinute: map[string]int64{"linux": 6000, "windows": 12000, "macos": 0}}
	w := reportWindow()
	r, err := Build(context.Background(), rows(jobs...), "fixture", w, rates)
	if err != nil {
		t.Fatal(err)
	}
	// Seconds: 90 + 121 + 60 + 15 + 0 = 286.
	// Per-job minute ceilings: 2 + 3 + 1 + 1 + 0 = 7.
	// Microdollars: 2*6000 + 3*12000 + 1*0 + 1*6000 = 54000.
	if !r.TotalsComplete || r.ElapsedNanoseconds != int64(286*time.Second) || r.RoundedJobMinutes != 7 ||
		r.MeteredJobs != 5 || r.NotRunJobs != 0 || r.DuplicateRows != 1 || len(r.Lines) != 5 ||
		r.Cost == nil || r.Cost.TotalMicros == nil || *r.Cost.TotalMicros != 54000 ||
		r.Cost.KnownSubtotalMicros != 54000 || r.Cost.UnpricedMeteredJobs != 0 {
		t.Fatalf("unexpected report: %+v, cost %+v", r, r.Cost)
	}
	if unbilled := r.Lines[2]; unbilled.Job.JobID != "unit-c" || unbilled.RateMicrosPerMinute == nil ||
		*unbilled.RateMicrosPerMinute != 0 || unbilled.EstimatedCostMicros == nil {
		t.Fatalf("explicit zero rate was not retained: %+v", unbilled)
	}
}

func TestJobStartWindow(t *testing.T) {
	w := reportWindow()
	r, err := Build(context.Background(), rows(
		jobAt("before", w.Start.Add(-time.Nanosecond), time.Minute),
		jobAt("included", w.Start, time.Nanosecond),
		jobAt("crosses", w.End.Add(-time.Second), time.Minute),
		jobAt("at_end", w.End, time.Minute),
		jobAt("finishes_at_end", w.End.Add(-time.Minute), time.Minute),
	), "fixture", w, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Lines) != 3 || r.RoundedJobMinutes != 3 || r.UnfinishedJobs != 0 ||
		r.ElapsedNanoseconds != int64(2*time.Minute)+1 || !r.TotalsComplete || r.Cost != nil {
		t.Fatalf("unexpected report: %+v", r)
	}
	if _, err := Build(context.Background(), rows(), "fixture", Window{w.Start.Add(time.Nanosecond), w.End}, nil); err == nil {
		t.Fatal("accepted a window shorter than 30 days")
	}
}

func TestMissingTimingAndUnknownRate(t *testing.T) {
	w := reportWindow()
	known := jobAt("known", w.Start, time.Minute)
	unpriced := jobAt("unpriced", w.Start, time.Minute)
	unpriced.RunnerClass = "unknown"
	missing := jobAt("missing", w.Start, time.Minute)
	missing.CompletedAt = time.Time{}
	negative := jobAt("negative", w.Start.Add(time.Second), -time.Second)
	wasStarted := jobAt("claimed_not_run", w.Start, time.Second)
	wasStarted.State = NotRun
	rates := &RateTable{Currency: "USD", Version: "fixture-v1", MicrosPerMinute: map[string]int64{"linux": 3000}}
	r, err := Build(context.Background(), rows(known, unpriced, missing, negative, wasStarted), "fixture", w, rates)
	if err != nil {
		t.Fatal(err)
	}
	if r.Cost.TotalMicros != nil || r.Cost.KnownSubtotalMicros != 3000 || r.Cost.UnpricedMeteredJobs != 1 ||
		r.TotalsComplete || r.UnknownTimingJobs != 3 || r.RoundedJobMinutes != 2 {
		t.Fatalf("unexpected report: %+v, cost %+v", r, r.Cost)
	}
}

func TestReadFailureDoesNotReturnPartialReport(t *testing.T) {
	w := reportWindow()
	readErr := errors.New("page could not be fetched")
	read := testReader(func(_ context.Context, q Request) (Page, error) {
		if q.Cursor != nil {
			return Page{}, readErr
		}
		next := "next"
		return Page{State: "more", Cursor: &next, Records: []Job{jobAt("some", w.Start, time.Minute)}}, nil
	})
	r, err := Build(context.Background(), read, "fixture", w, nil)
	if !errors.Is(err, readErr) || r.Model != "" || len(r.Lines) != 0 {
		t.Fatalf("got %+v, %v", r, err)
	}
}

func TestConflictingIdentityQuarantined(t *testing.T) {
	w := reportWindow()
	a := jobAt("same", w.Start, time.Minute)
	b := jobAt("same", w.Start, 2*time.Minute)
	for _, page := range []testReader{rows(a, b), rows(b, a)} {
		r, err := Build(context.Background(), page, "fixture", w, nil)
		if err != nil || r.ConflictingJobs != 1 || r.MeteredJobs != 0 || r.TotalsComplete {
			t.Fatalf("%+v %v", r, err)
		}
	}
}

func TestContextAndCostOverflow(t *testing.T) {
	w := reportWindow()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Build(ctx, rows(), "fixture", w, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
	rates := &RateTable{Currency: "USD", Version: "fixture-v1", MicrosPerMinute: map[string]int64{"linux": math.MaxInt64}}
	if _, err := Build(context.Background(), rows(jobAt("large", w.Start, 2*time.Minute)), "fixture", w, rates); err == nil {
		t.Fatal("accepted cost overflow")
	}
}

func TestUnattributableStarts(t *testing.T) {
	w := reportWindow()
	for _, state := range []State{Completed, NotRun} {
		j := jobAt("missing-start", w.Start, time.Minute)
		j.StartedAt = time.Time{}
		j.State = state
		r, err := Build(context.Background(), rows(j), "fixture", w, nil)
		if err != nil || len(r.Lines) != 0 || r.ListingComplete != (state == NotRun) {
			t.Fatalf("%+v %v", r, err)
		}
	}
}

func TestTerminalEnrichmentInEitherOrder(t *testing.T) {
	w := reportWindow()
	initial := jobAt("run", w.Start, time.Minute)
	initial.State = InProgress
	initial.CompletedAt = time.Time{}
	initial.RunnerClass = "unknown"
	final := jobAt("run", w.Start, time.Minute)
	for _, read := range []testReader{rows(initial, final, initial), rows(final, initial, initial)} {
		r, err := Build(context.Background(), read, "fixture", w, nil)
		if err != nil || !r.TotalsComplete || r.MeteredJobs != 1 || r.DuplicateRows != 1 || r.Lines[0].Job != final {
			t.Fatalf("%+v %v", r, err)
		}
	}
}

func TestAdjacentWindowsAndCursorCycle(t *testing.T) {
	w := reportWindow()
	w.Start = w.Start.Add(-2 * 24 * time.Hour)
	boundary := w.Start.Add(31 * 24 * time.Hour)
	calls := 0
	read := testReader(func(_ context.Context, q Request) (Page, error) {
		calls++
		switch calls {
		case 1, 2:
			if q.From != w.Start || q.To != boundary {
				t.Fatalf("first window %+v", q)
			}
			token := "cycle"
			return Page{State: "more", Cursor: &token}, nil
		case 3:
			if q.From != boundary || q.To != w.End || q.Cursor != nil {
				t.Fatalf("next window %+v", q)
			}
			return Page{State: "complete", Records: []Job{jobAt("retry", boundary, time.Minute)}}, nil
		default:
			t.Fatal("unexpected page")
			return Page{}, nil
		}
	})
	r, err := Build(context.Background(), read, "fixture", w, nil)
	if err != nil || calls != 3 || r.ListingComplete || r.Coverage[0].Reason != "unstable_listing" || r.MeteredJobs != 1 {
		t.Fatalf("%+v %v", r, err)
	}
}

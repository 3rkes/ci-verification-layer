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

type testReader func(context.Context, Window, func(Job) error) error

func (f testReader) ReadJobs(c context.Context, w Window, yield func(Job) error) error {
	return f(c, w, yield)
}

func rows(jobs ...Job) testReader {
	return func(_ context.Context, _ Window, yield func(Job) error) error {
		for _, job := range jobs {
			if err := yield(job); err != nil {
				return err
			}
		}
		return nil
	}
}

func reportWindow() Window {
	return RecentWindow(time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC))
}

func jobAt(id string, run time.Time, elapsed time.Duration) Job {
	return Job{
		Key:          JobKey{RunID: id, Attempt: 1, JobID: "test"},
		RunCreatedAt: run,
		StartedAt:    run,
		CompletedAt:  run.Add(elapsed),
		State:        Completed,
		RunnerClass:  "fake",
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
	rates := &RateTable{Currency: "USD", Version: "fixture-v1", MicrosPerMinute: map[string]int64{"linux": 6000, "other": 12000, "zero": 0}}
	w := reportWindow()
	r, err := Build(context.Background(), testReader(func(c context.Context, got Window, yield func(Job) error) error {
		if got != w {
			t.Fatalf("reader got window %+v; want %+v", got, w)
		}
		return rows(jobs...).ReadJobs(c, got, yield)
	}), w, rates)
	if err != nil {
		t.Fatal(err)
	}
	// Seconds: 90 + 121 + 60 + 15 + 0 = 286.
	// Per-job minute ceilings: 2 + 3 + 1 + 1 + 0 = 7.
	// Microdollars: 2*6000 + 3*12000 + 1*0 + 1*6000 = 54000.
	if !r.TotalsComplete || r.ElapsedNanoseconds != int64(286*time.Second) || r.RoundedJobMinutes != 7 ||
		r.MeteredJobs != 5 || r.NotRunJobs != 1 || r.DuplicateRows != 1 || len(r.Lines) != 6 ||
		r.Cost == nil || r.Cost.TotalMicros == nil || *r.Cost.TotalMicros != 54000 ||
		r.Cost.KnownSubtotalMicros != 54000 || r.Cost.UnpricedMeteredJobs != 0 {
		t.Fatalf("unexpected report: %+v, cost %+v", r, r.Cost)
	}
	if unbilled := r.Lines[3]; unbilled.Job.Key.JobID != "unit-c" || unbilled.RateMicrosPerMinute == nil ||
		*unbilled.RateMicrosPerMinute != 0 || unbilled.EstimatedCostMicros == nil {
		t.Fatalf("explicit zero rate was not retained: %+v", unbilled)
	}
}

func TestWindowAndSnapshot(t *testing.T) {
	w := reportWindow()
	r, err := Build(context.Background(), rows(
		jobAt("before", w.Start.Add(-time.Nanosecond), time.Minute),
		jobAt("included", w.Start, time.Nanosecond),
		jobAt("crosses", w.End.Add(-time.Second), time.Minute),
		jobAt("at_end", w.End, time.Minute),
		jobAt("finishes_at_end", w.End.Add(-time.Minute), time.Minute),
	), w, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Lines) != 3 || r.RoundedJobMinutes != 2 || r.UnfinishedJobs != 1 ||
		r.ElapsedNanoseconds != int64(time.Minute)+1 || r.TotalsComplete || r.Cost != nil {
		t.Fatalf("unexpected report: %+v", r)
	}
	if _, err := Build(context.Background(), rows(), Window{w.Start.Add(time.Nanosecond), w.End}, nil); err == nil {
		t.Fatal("accepted a window shorter than 30 days")
	}
}

func TestMissingTimingAndUnknownRate(t *testing.T) {
	w := reportWindow()
	known := jobAt("known", w.Start, time.Minute)
	unpriced := jobAt("unpriced", w.Start, time.Minute)
	unpriced.RunnerClass = "unknown-class"
	missing := jobAt("missing", w.Start, time.Minute)
	missing.CompletedAt = time.Time{}
	negative := jobAt("negative", w.Start.Add(time.Second), -time.Second)
	wasStarted := jobAt("claimed_not_run", w.Start, time.Second)
	wasStarted.State = NotRun
	rates := &RateTable{Currency: "USD", Version: "fixture-v1", MicrosPerMinute: map[string]int64{"fake": 3000}}
	r, err := Build(context.Background(), rows(known, unpriced, missing, negative, wasStarted), w, rates)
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
	read := testReader(func(_ context.Context, _ Window, yield func(Job) error) error {
		if err := yield(jobAt("some", w.Start, time.Minute)); err != nil {
			return err
		}
		return readErr
	})
	r, err := Build(context.Background(), read, w, nil)
	if !errors.Is(err, readErr) || r.Model != "" || len(r.Lines) != 0 {
		t.Fatalf("got %+v, %v", r, err)
	}
}

func TestConflictingIdentityRejectedEvenIfReaderSwallowsError(t *testing.T) {
	w := reportWindow()
	read := testReader(func(_ context.Context, _ Window, yield func(Job) error) error {
		_ = yield(jobAt("same", w.Start, time.Minute))
		_ = yield(jobAt("same", w.Start, 2*time.Minute))
		return nil
	})
	if r, err := Build(context.Background(), read, w, nil); err == nil || len(r.Lines) != 0 {
		t.Fatalf("got %+v, %v", r, err)
	}
}

func TestContextAndCostOverflow(t *testing.T) {
	w := reportWindow()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Build(ctx, rows(), w, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
	rates := &RateTable{Currency: "USD", Version: "fixture-v1", MicrosPerMinute: map[string]int64{"fake": math.MaxInt64}}
	if _, err := Build(context.Background(), rows(jobAt("large", w.Start, 2*time.Minute)), w, rates); err == nil {
		t.Fatal("accepted cost overflow")
	}
}

func TestNotRunConfirmationAtSnapshot(t *testing.T) {
	w := reportWindow()
	rates := &RateTable{Currency: "USD", Version: "fixture"}
	for _, tc := range []struct {
		name string
		at   time.Time
		want Disposition
	}{
		{"before creation", w.Start.Add(-time.Second), InsufficientTimes},
		{"at cutoff", w.End, ConfirmedNotRun},
		{"after cutoff", w.End.Add(time.Second), Unfinished},
	} {
		t.Run(tc.name, func(t *testing.T) {
			job := Job{Key: JobKey{"run", 2, "job"}, RunCreatedAt: w.Start, State: NotRun, CompletedAt: tc.at}
			r, err := Build(context.Background(), rows(job), w, rates)
			if err != nil {
				t.Fatal(err)
			}
			complete := tc.want == ConfirmedNotRun
			if len(r.Lines) != 1 || r.Lines[0].Disposition != tc.want || r.TotalsComplete != complete || (r.Cost.TotalMicros != nil) != complete {
				t.Fatalf("unexpected snapshot: %+v, cost %+v", r, r.Cost)
			}
		})
	}
}

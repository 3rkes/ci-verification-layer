// Package wastereport aggregates read-only CI job history, independent of its provider.
package wastereport

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

const (
	// MinimumWindow is thirty 24-hour periods, independent of local clock changes.
	MinimumWindow = 30 * 24 * time.Hour
	MeteringModel = "elapsed-ceiling-per-job-v1"
)

// Window selects runs by creation time, inclusive at Start and exclusive at End.
// End is also the evaluation cutoff: jobs completing later are not metered yet.
type Window struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// RecentWindow returns an auditable 30-day window ending at a caller-supplied instant.
func RecentWindow(asOf time.Time) Window {
	end := asOf.UTC()
	return Window{Start: end.Add(-MinimumWindow), End: end}
}

// HistoryReader yields normalized job metadata for all attempts in the selected
// run-creation cohort. It must propagate callback and read errors, not present
// an interrupted history as a complete report. Calls to yield must be serial.
type HistoryReader interface {
	ReadJobs(ctx context.Context, window Window, yield func(Job) error) error
}

// JobKey identifies execution metadata across paginated and repeated reads.
// Separate attempts remain separate even if a provider reuses a job ID.
type JobKey struct {
	RunID   string `json:"run_id"`
	Attempt int    `json:"attempt"`
	JobID   string `json:"job_id"`
}

type State string

const (
	Completed  State = "completed"
	InProgress State = "in_progress"
	NotRun     State = "not_run" // Source explicitly confirms no runner was used.
	Unknown    State = "unknown"
)

type Job struct {
	Key          JobKey    `json:"key"`
	RunCreatedAt time.Time `json:"run_created_at"`
	StartedAt    time.Time `json:"started_at"`
	CompletedAt  time.Time `json:"completed_at"`
	State        State     `json:"state"`
	RunnerClass  string    `json:"runner_class"`
}

// RateTable is opt-in. Rates are integer millionths of Currency per rounded
// minute, not assumed provider invoice prices. Use an explicit zero for a known
// zero rate; an absent class remains unpriced. Version identifies rate provenance.
type RateTable struct {
	Currency        string
	Version         string
	MicrosPerMinute map[string]int64
}

type Disposition string

const (
	Metered           Disposition = "metered"
	ConfirmedNotRun   Disposition = "confirmed_not_run"
	Unfinished        Disposition = "unfinished_at_cutoff"
	InsufficientTimes Disposition = "missing_or_invalid_execution_metadata"
)

type AuditLine struct {
	Job                 Job         `json:"job"`
	Disposition         Disposition `json:"disposition"`
	ElapsedNanoseconds  int64       `json:"elapsed_nanoseconds"`
	RoundedJobMinutes   int64       `json:"rounded_job_minutes"`
	RateMicrosPerMinute *int64      `json:"rate_micros_per_minute,omitempty"`
	EstimatedCostMicros *int64      `json:"estimated_cost_micros,omitempty"`
}

type Estimate struct {
	Currency            string `json:"currency"`
	RateVersion         string `json:"rate_version"`
	KnownSubtotalMicros int64  `json:"known_subtotal_micros"`
	UnpricedMeteredJobs int    `json:"unpriced_metered_jobs"`
	// TotalMicros is absent when any observed job is unfinished, has
	// inadequate timing information, or cannot be priced.
	TotalMicros *int64 `json:"total_micros,omitempty"`
}

type Report struct {
	Window             Window      `json:"window"`
	Model              string      `json:"model"`
	ElapsedNanoseconds int64       `json:"elapsed_nanoseconds"`
	RoundedJobMinutes  int64       `json:"rounded_job_minutes"`
	MeteredJobs        int         `json:"metered_jobs"`
	NotRunJobs         int         `json:"not_run_jobs"`
	UnfinishedJobs     int         `json:"unfinished_jobs"`
	UnknownTimingJobs  int         `json:"unknown_timing_jobs"`
	DuplicateRows      int         `json:"duplicate_rows"`
	TotalsComplete     bool        `json:"totals_complete"`
	Cost               *Estimate   `json:"cost,omitempty"`
	Lines              []AuditLine `json:"lines"`
}

// Build returns observed execution totals, not workflow wall-clock or invoice
// totals. It never runs jobs. A failed history read yields no partial report;
// incomplete execution metadata is visible and does not silently become zero.
func Build(ctx context.Context, reader HistoryReader, window Window, rates *RateTable) (Report, error) {
	if reader == nil {
		return Report{}, errors.New("history reader is required")
	}
	if window.Start.IsZero() || window.End.IsZero() || window.End.Sub(window.Start) < MinimumWindow {
		return Report{}, errors.New("history window must span at least 30 days")
	}
	window = Window{Start: window.Start.UTC(), End: window.End.UTC()}
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	out := Report{Window: window, Model: MeteringModel, Lines: []AuditLine{}}
	if rates != nil {
		if strings.TrimSpace(rates.Currency) == "" || strings.TrimSpace(rates.Version) == "" {
			return Report{}, errors.New("rate currency and version are required")
		}
		for class, value := range rates.MicrosPerMinute {
			if strings.TrimSpace(class) == "" || value < 0 {
				return Report{}, errors.New("runner rates need a nonempty class and nonnegative price")
			}
		}
		out.Cost = &Estimate{Currency: rates.Currency, RateVersion: rates.Version}
	}
	seen := make(map[JobKey]Job)
	var yieldErr error
	err := reader.ReadJobs(ctx, window, func(job Job) error {
		// Keep the first failure even if an adapter accidentally swallows it.
		if yieldErr != nil {
			return yieldErr
		}
		yieldErr = addJob(ctx, &out, seen, job, rates)
		return yieldErr
	})
	if yieldErr != nil {
		return Report{}, yieldErr
	}
	if err != nil {
		return Report{}, fmt.Errorf("read CI history: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	sort.Slice(out.Lines, func(i, j int) bool {
		a, b := out.Lines[i].Job.Key, out.Lines[j].Job.Key
		if a.RunID != b.RunID {
			return a.RunID < b.RunID
		}
		if a.Attempt != b.Attempt {
			return a.Attempt < b.Attempt
		}
		return a.JobID < b.JobID
	})
	out.TotalsComplete = out.UnfinishedJobs == 0 && out.UnknownTimingJobs == 0
	if out.Cost != nil && out.TotalsComplete && out.Cost.UnpricedMeteredJobs == 0 {
		out.Cost.TotalMicros = intPtr(out.Cost.KnownSubtotalMicros)
	}
	return out, nil
}

func addJob(ctx context.Context, out *Report, seen map[JobKey]Job, job Job, rates *RateTable) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if job.RunCreatedAt.IsZero() {
		return errors.New("job row has no run creation time")
	}
	if job.RunCreatedAt.Before(out.Window.Start) || !job.RunCreatedAt.Before(out.Window.End) {
		return nil
	}
	if strings.TrimSpace(job.Key.RunID) == "" || job.Key.Attempt < 1 || strings.TrimSpace(job.Key.JobID) == "" {
		return errors.New("job row has an incomplete identity")
	}
	job.RunCreatedAt = job.RunCreatedAt.UTC().Round(0)
	job.StartedAt = job.StartedAt.UTC().Round(0)
	job.CompletedAt = job.CompletedAt.UTC().Round(0)
	if prior, ok := seen[job.Key]; ok {
		if prior != job {
			return fmt.Errorf("inconsistent job metadata across history pages for %+v", job.Key)
		}
		out.DuplicateRows++
		return nil
	}
	seen[job.Key] = job
	line := AuditLine{Job: job}
	unrun := job.State == NotRun && job.StartedAt.IsZero()
	switch {
	case (job.State == InProgress && job.CompletedAt.IsZero()) ||
		((job.State == Completed || unrun) && job.CompletedAt.After(out.Window.End)):
		line.Disposition = Unfinished
		out.UnfinishedJobs++
	case unrun && (job.CompletedAt.IsZero() || !job.CompletedAt.Before(job.RunCreatedAt)):
		line.Disposition = ConfirmedNotRun
		out.NotRunJobs++
	case job.State != Completed || job.StartedAt.IsZero() || job.CompletedAt.IsZero() ||
		job.StartedAt.Before(job.RunCreatedAt) || job.CompletedAt.Before(job.StartedAt):
		line.Disposition = InsufficientTimes
		out.UnknownTimingJobs++
	default:
		line.Disposition = Metered
		out.MeteredJobs++
		elapsed := job.CompletedAt.Sub(job.StartedAt)
		// time.Sub saturates on durations not representable by time.Duration.
		if job.StartedAt.Add(elapsed).Before(job.CompletedAt) {
			return errors.New("CI job duration exceeds report range")
		}
		line.ElapsedNanoseconds = int64(elapsed)
		line.RoundedJobMinutes = int64(elapsed / time.Minute)
		if elapsed%time.Minute != 0 {
			line.RoundedJobMinutes++
		}
		if out.ElapsedNanoseconds > math.MaxInt64-line.ElapsedNanoseconds ||
			out.RoundedJobMinutes > math.MaxInt64-line.RoundedJobMinutes {
			return errors.New("CI duration totals exceed report range")
		}
		out.ElapsedNanoseconds += line.ElapsedNanoseconds
		out.RoundedJobMinutes += line.RoundedJobMinutes
		if rates != nil {
			price, ok := rates.MicrosPerMinute[job.RunnerClass]
			if !ok {
				out.Cost.UnpricedMeteredJobs++
			} else {
				if price != 0 && line.RoundedJobMinutes > math.MaxInt64/price {
					return errors.New("CI cost estimate exceeds report range")
				}
				cost := line.RoundedJobMinutes * price
				if out.Cost.KnownSubtotalMicros > math.MaxInt64-cost {
					return errors.New("CI cost subtotal exceeds report range")
				}
				line.RateMicrosPerMinute, line.EstimatedCostMicros = intPtr(price), intPtr(cost)
				out.Cost.KnownSubtotalMicros += cost
			}
		}
	}
	out.Lines = append(out.Lines, line)
	return nil
}

func intPtr(v int64) *int64 { return &v }

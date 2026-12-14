// Package wastereport aggregates read-only CI job history, independent of its provider.
package wastereport

import (
	"context"
	"errors"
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

// Window attributes entire executions by start in [Start, End).
type Window struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// RecentWindow returns an auditable 30-day window ending at a caller-supplied instant.
func RecentWindow(asOf time.Time) Window {
	end := asOf.UTC()
	return Window{Start: end.Add(-MinimumWindow), End: end}
}

// JobKey identifies one execution within a repository.
type JobKey struct {
	RepoID  string `json:"repo_id"`
	RunID   string `json:"run_id"`
	Attempt string `json:"run_attempt_id"`
	JobID   string `json:"job_id"`
}

type State string

const (
	Completed  State = "completed"
	Pending    State = "pending"
	InProgress State = "running"
	NotRun     State = "not_run" // Source explicitly confirms no runner was used.
	Unknown    State = "unknown"
)

type Job struct {
	JobKey
	WorkflowID  string    `json:"workflow_id"`
	StartedAt   time.Time `json:"started_at"`
	CompletedAt time.Time `json:"ended_at"`
	State       State     `json:"status"`
	RunnerClass string    `json:"runner_category"`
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
	Unfinished        Disposition = "unfinished"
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
	RepoID             string      `json:"repo_id"`
	Coverage           []Coverage  `json:"coverage"`
	ListingComplete    bool        `json:"listing_complete"`
	UnknownStartJobs   int         `json:"unknown_start_jobs"` // Unattributable candidates outside the per-window job counts.
	ConflictingJobs    int         `json:"conflicting_jobs"`
	BilledCost         *int64      `json:"billed_cost_micros"` // Always unknown from job metadata.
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

// Build sums observed executions for a repository. A normalized interruption
// retains successfully read pages as partial evidence. A reader error aborts.
func Build(ctx context.Context, reader HistoryReader, repoID string, window Window, rates *RateTable) (Report, error) {
	if reader == nil || strings.TrimSpace(repoID) == "" {
		return Report{}, errors.New("repository and history reader are required")
	}
	if window.Start.IsZero() || window.End.IsZero() || window.End.Sub(window.Start) < MinimumWindow {
		return Report{}, errors.New("history window must span at least 30 days")
	}
	window = Window{Start: window.Start.UTC(), End: window.End.UTC()}
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	out := Report{RepoID: repoID, ListingComplete: true, Window: window, Model: MeteringModel, Lines: []AuditLine{}}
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
	observations := make(map[JobKey]map[Job]bool)
	for start := window.Start; start.Before(window.End); {
		end := start.Add(31 * 24 * time.Hour)
		if end.After(window.End) {
			end = window.End
		}
		coverage, err := collect(ctx, reader, Request{Version: 1, RepoID: repoID, From: start, To: end}, observations)
		if err != nil {
			return Report{}, err
		}
		out.Coverage = append(out.Coverage, coverage)
		out.ListingComplete = out.ListingComplete && coverage.State == "complete"
		out.DuplicateRows += coverage.DuplicateRows
		start = end
	}
	for _, variants := range observations {
		if err := ctx.Err(); err != nil {
			return Report{}, err
		}
		job, conflict := reconcile(variants)
		if conflict {
			out.ConflictingJobs++
			continue
		}
		if job.StartedAt.IsZero() {
			if job.State != NotRun {
				out.UnknownStartJobs++
				out.ListingComplete = false
			}
			continue
		}
		if job.StartedAt.Before(window.Start) || !job.StartedAt.Before(window.End) {
			continue
		}
		if err := addJob(&out, job, rates); err != nil {
			return Report{}, err
		}
	}
	sort.Slice(out.Lines, func(i, j int) bool {
		a, b := out.Lines[i].Job.JobKey, out.Lines[j].Job.JobKey
		if a.RunID != b.RunID {
			return a.RunID < b.RunID
		}
		if a.Attempt != b.Attempt {
			return a.Attempt < b.Attempt
		}
		return a.JobID < b.JobID
	})
	out.TotalsComplete = out.ListingComplete && out.ConflictingJobs == 0 && out.UnfinishedJobs == 0 && out.UnknownTimingJobs == 0
	if out.Cost != nil && out.TotalsComplete && out.Cost.UnpricedMeteredJobs == 0 {
		out.Cost.TotalMicros = intPtr(out.Cost.KnownSubtotalMicros)
	}
	return out, nil
}

func addJob(out *Report, job Job, rates *RateTable) error {
	line := AuditLine{Job: job}
	switch {
	case (job.State == Pending || job.State == InProgress) && job.CompletedAt.IsZero():
		line.Disposition = Unfinished
		out.UnfinishedJobs++
	case job.State != Completed || job.CompletedAt.IsZero() || job.CompletedAt.Before(job.StartedAt):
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
			if !ok || job.RunnerClass == "unknown" {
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

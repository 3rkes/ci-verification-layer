package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

const (
	days = 30
	groups = 16
	pageLimit = 100
	acquisitionBudget = 5 * time.Second
)

type window struct {
	From time.Time `json:"from_utc"`
	To time.Time `json:"to_utc"`
}

type job struct {
	Repo string `json:"repo_id"`
	Workflow string `json:"workflow_id"`
	Run string `json:"run_id"`
	Attempt string `json:"run_attempt_id"`
	Job string `json:"job_id"`
	Status string `json:"status"`
	Category string `json:"runner_category"`
	Start time.Time `json:"started_at"`
	End time.Time `json:"ended_at"`
}

func fixture() (window, [][]job, error) {
	var source struct {
		Request window
		Calls []struct { Result struct { Records []job } }
	}
	data, err := os.ReadFile("../../../api/history/transcript.json")
	if err != nil { return window{}, nil, err }
	if err := json.Unmarshal(data, &source); err != nil { return window{}, nil, err }
	w := source.Request
	if w.To.Sub(w.From) != days*24*time.Hour { return w, nil, fmt.Errorf("expected a 30-day fixture") }
	pages := make([][]job, days)
	for day := range pages {
		for group := 0; group < groups; group++ {
			for _, call := range source.Calls {
				for _, row := range call.Result.Records {
					if row.Start.IsZero() { return w, nil, fmt.Errorf("fixture row missing start") }
					offset := w.From.AddDate(0, 0, day).Sub(row.Start.UTC().Truncate(24*time.Hour))
					row.Run = fmt.Sprintf("%d/%d/%s", day, group, row.Run)
					row.Start = row.Start.Add(offset)
					if !row.End.IsZero() { row.End = row.End.Add(offset) }
					pages[day] = append(pages[day], row)
				}
			}
		}
	}
	return w, pages, nil
}

type report struct {
	window
	Evidence string `json:"evidence"`
	Coverage string `json:"coverage"`
	Calls int `json:"calls"`
	Distinct int `json:"acquired_distinct_jobs"`
	Unmeasured int `json:"acquired_unmeasured_jobs"`
	Subtotal *int64 `json:"measured_subtotal_seconds"`
	Full *int64 `json:"full_window_seconds"`
}

func acquire(pages [][]job, maxCalls int, deadline time.Time, now func() time.Time, truncated bool) ([]job, int, string) {
	var rows []job
	for i, page := range pages {
		if !now().Before(deadline) { return rows, i, "timeout" }
		if i >= maxCalls { return rows, i, "call_limit" }
		if len(page) > pageLimit { return rows, i+1, "truncated" }
		received := append(rows, page...)
		if !now().Before(deadline) { return rows, i+1, "timeout" }
		rows = received
	}
	if truncated { return rows, len(pages), "truncated" }
	return rows, len(pages), "complete"
}

func account(r *report, rows []job) error {
	seen := make(map[[4]string]job)
	var seconds int64
	for _, row := range rows {
		// Compare instants without changing the caller’s rows or rounding fractions.
		row.Start, row.End = row.Start.UTC(), row.End.UTC()
		id := [4]string{row.Repo, row.Run, row.Attempt, row.Job}
		if prior, exists := seen[id]; exists {
			if prior != row { return fmt.Errorf("conflicting fixture redelivery") }
			continue
		}
		seen[id] = row
	}

	// Reconcile all deliveries first, including conflicts across a boundary.
	for _, row := range seen {
		if !row.Start.IsZero() && (row.Start.Before(r.From) || !row.Start.Before(r.To)) {
			continue
		}
		r.Distinct++
		if row.Status != "completed" || row.Start.IsZero() || row.End.IsZero() || row.End.Before(row.Start) ||
			row.End.Nanosecond() != row.Start.Nanosecond() {
			r.Unmeasured++
			continue
		}
		// Matching fractions cancel. Unix seconds avoid Duration saturation.
		seconds += row.End.Unix() - row.Start.Unix()
	}
	if r.Coverage == "complete" && r.Unmeasured == 0 { r.Full = &seconds }
	if r.Full != nil || r.Distinct > r.Unmeasured { r.Subtotal = &seconds }
	return nil
}

type elapsed struct {
	Acquisition time.Duration `json:"acquisition"`
	Compute time.Duration `json:"compute"`
	Render time.Duration `json:"render"`
	EndToEnd time.Duration `json:"end_to_end"`
}

func run(w window, pages [][]job, maxCalls int, budget time.Duration, truncated bool, now func() time.Time) ([]byte, elapsed, error) {
	start := now()
	w.From, w.To = w.From.UTC(), w.To.UTC()
	if w.From.IsZero() || w.To.IsZero() || w.To.Sub(w.From) != days*24*time.Hour {
		return nil, elapsed{}, fmt.Errorf("expected a nonzero 30-day UTC window")
	}
	rows, calls, coverage := acquire(pages, maxCalls, start.Add(budget), now, truncated)
	acquired := now()
	r := report{window: w, Evidence: "synthetic", Coverage: coverage, Calls: calls}
	if err := account(&r, rows); err != nil { return nil, elapsed{}, err }
	computed := now()
	rendered, err := json.Marshal(r)
	finished := now()
	return rendered, elapsed{acquired.Sub(start), computed.Sub(acquired), finished.Sub(computed), finished.Sub(start)}, err
}

func execute() error {
	w, pages, err := fixture()
	if err != nil { return err }
	result, times, err := run(w, pages, days, acquisitionBudget, false, time.Now)
	if err != nil { return err }
	fmt.Println(string(result))
	return json.NewEncoder(os.Stdout).Encode(map[string]elapsed{"synthetic_elapsed_ns": times})
}

func main() {
	if err := execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

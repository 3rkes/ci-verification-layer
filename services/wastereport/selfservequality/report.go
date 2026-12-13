package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

type window struct {
	Repo string    `json:"repo_id"`
	From time.Time `json:"from_utc"`
	To   time.Time `json:"to_utc"`
}
type record struct {
	Repo    string     `json:"repo_id"`
	Run     string     `json:"run_id"`
	Attempt string     `json:"run_attempt_id"`
	Job     string     `json:"job_id"`
	Status  string     `json:"status"`
	Start   *time.Time `json:"started_at"`
	End     *time.Time `json:"ended_at"`
}
type page struct {
	Records []record
	State   string
	Reason  *string
	Cursor  *string
}
type summary struct {
	State           string  `json:"history_state"`
	Reason          *string `json:"history_reason"`
	Runs            int     `json:"observed_run_attempts"`
	Jobs            int     `json:"observed_job_attempts"`
	WindowRuns      *int    `json:"window_run_attempts_with_job_starts"`
	WindowJobs      *int    `json:"window_job_attempts"`
	UnknownDuration int     `json:"observed_jobs_with_unknown_duration"`
	MissingTests    int     `json:"observed_run_attempts_missing_test_evidence"`
	UncertainAgent  int     `json:"observed_run_attempts_with_uncertain_agent_attribution"`
}
type appendix struct {
	Evidence string             `json:"evidence_type"`
	Sources  map[string]summary `json:"sources"`
}

func measured(rows []record) bool {
	start := rows[0].Start
	var end *time.Time
	completed := false
	for _, row := range rows {
		if !row.Start.Equal(*start) {
			return false
		}
		completed = completed || row.Status == "completed"
		if row.End != nil {
			if end != nil && !end.Equal(*row.End) {
				return false
			}
			end = row.End
		}
	}
	return completed && end != nil && !end.Before(*start)
}

func summarize(w window, pages []page) summary {
	runs := make(map[[3]string]bool)
	jobs := make(map[[4]string][]record)
	for _, p := range pages {
		for _, row := range p.Records {
			if row.Repo != w.Repo || row.Status == "not_run" || row.Start == nil ||
				row.Start.Before(w.From) || !row.Start.Before(w.To) {
				continue
			}
			runs[[3]string{row.Repo, row.Run, row.Attempt}] = true
			key := [4]string{row.Repo, row.Run, row.Attempt, row.Job}
			jobs[key] = append(jobs[key], row)
		}
	}
	s := summary{State: "unknown", Runs: len(runs), Jobs: len(jobs), MissingTests: len(runs), UncertainAgent: len(runs)}
	for _, rows := range jobs {
		if !measured(rows) {
			s.UnknownDuration++
		}
	}
	if len(pages) > 0 {
		last := pages[len(pages)-1]
		s.State, s.Reason = last.State, last.Reason
		if last.State == "complete" && last.Cursor == nil {
			runs, jobs := s.Runs, s.Jobs
			s.WindowRuns, s.WindowJobs = &runs, &jobs
		}
	}
	return s
}

func readFixture(name string, dest any) error {
	data, err := os.ReadFile(filepath.Join("../../..", name))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, dest); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

func report() (appendix, error) {
	const transcriptFile = "api/history/transcript.json"
	const gapFile = "api/history/created-window-gap.json"
	var transcript struct {
		Request window
		Calls   []struct{ Result page }
	}
	var gap struct {
		window
		Expected page
	}
	if err := readFixture(transcriptFile, &transcript); err != nil {
		return appendix{}, err
	}
	if err := readFixture(gapFile, &gap); err != nil {
		return appendix{}, err
	}
	var pages []page
	for _, call := range transcript.Calls {
		pages = append(pages, call.Result)
	}
	gap.Repo = transcript.Request.Repo
	return appendix{"synthetic", map[string]summary{
		transcriptFile: summarize(transcript.Request, pages),
		gapFile:        summarize(gap.window, []page{gap.Expected}),
	}}, nil
}

func main() {
	result, err := report()
	if err == nil {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		err = enc.Encode(result)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

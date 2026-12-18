package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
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

// Decode timestamps separately so one unreadable timestamp cannot discard other jobs.
func (r *record) UnmarshalJSON(data []byte) error {
	type fields record
	var wire struct {
		fields
		Start json.RawMessage `json:"started_at"`
		End   json.RawMessage `json:"ended_at"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	*r = record(wire.fields)
	var stamp string
	if json.Unmarshal(wire.Start, &stamp) == nil && strings.HasSuffix(stamp, "Z") {
		if start, err := time.Parse(time.RFC3339Nano, stamp); err == nil && !start.IsZero() {
			r.Start = &start
		}
	}
	var end *time.Time
	if json.Unmarshal(wire.End, &end) == nil {
		r.End = end
	}
	return nil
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

type membership int

const (
	outside membership = iota
	inside
	unresolved
)

// Reconcile every delivery before deciding membership in the start window.
func locate(w window, rows []record) (membership, *time.Time) {
	var start *time.Time
	var candidate, conflict, unrun, attempted bool
	for _, row := range rows {
		if row.Status == "not_run" {
			unrun = true
			continue
		}
		attempted = true
		if row.Start == nil || row.Start.IsZero() {
			continue
		}
		if start != nil && !row.Start.Equal(*start) {
			conflict = true
		}
		start = row.Start
		candidate = candidate || (!start.Before(w.From) && start.Before(w.To))
	}
	switch {
	case !attempted:
		return outside, nil
	case start == nil:
		return unresolved, nil
	case !candidate:
		return outside, nil
	case conflict || unrun:
		return unresolved, nil
	default:
		return inside, start
	}
}

func measured(start time.Time, rows []record) bool {
	var end *time.Time
	completed := false
	for _, row := range rows {
		completed = completed || row.Status == "completed"
		if row.End != nil {
			if end != nil && !end.Equal(*row.End) {
				return false
			}
			end = row.End
		}
	}
	return completed && end != nil && !end.Before(start)
}

func summarize(w window, pages []page) summary {
	jobs := make(map[[4]string][]record)
	incomplete := false
	for _, p := range pages {
		for _, row := range p.Records {
			if row.Repo == w.Repo {
				if strings.TrimSpace(row.Run) == "" || strings.TrimSpace(row.Attempt) == "" || strings.TrimSpace(row.Job) == "" {
					// Unidentified deliveries cannot resolve one another's missing starts.
					if membership, _ := locate(w, []record{row}); membership != outside {
						incomplete = true
					}
					continue
				}
				key := [4]string{row.Repo, row.Run, row.Attempt, row.Job}
				jobs[key] = append(jobs[key], row)
			}
		}
	}
	runs := make(map[[3]string]bool)
	s := summary{State: "unknown"}
	uncertain := false
	for key, rows := range jobs {
		membership, start := locate(w, rows)
		switch membership {
		case unresolved:
			uncertain = true
		case inside:
			runs[[3]string{key[0], key[1], key[2]}] = true
			s.Jobs++
			if !measured(*start, rows) {
				s.UnknownDuration++
			}
		}
	}
	s.Runs, s.MissingTests, s.UncertainAgent = len(runs), len(runs), len(runs)
	if len(pages) > 0 {
		last := pages[len(pages)-1]
		s.State, s.Reason = last.State, last.Reason
		if last.State == "complete" {
			if last.Cursor != nil {
				s.State = "more"
			} else if incomplete {
				reason := "incomplete_identity"
				s.State, s.Reason = "partial", &reason
			} else if uncertain {
				reason := "unknown_start"
				s.State, s.Reason = "partial", &reason
			} else {
				runs, jobs := s.Runs, s.Jobs
				s.WindowRuns, s.WindowJobs = &runs, &jobs
			}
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

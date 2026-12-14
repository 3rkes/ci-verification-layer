// Command selfserveaccount reports observed job minutes from local synthetic snapshots.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"os"
	"regexp"
	"time"
)

type scope struct {
	Repo string `json:"repo_id"`
	From string `json:"from_utc"`
	To   string `json:"to_utc"`
}
type identity struct {
	Repo    string `json:"repo_id"`
	Run     string `json:"run_id"`
	Attempt string `json:"run_attempt_id"`
	Job     string `json:"job_id"`
}

func (id identity) valid(repo string) bool {
	return id.Repo == repo && id.Run != "" && id.Attempt != "" && id.Job != ""
}

type job struct {
	identity
	Workflow string  `json:"workflow_id"`
	Runner   string  `json:"runner_category"`
	Status   string  `json:"status"`
	Start    *string `json:"started_at"`
	End      *string `json:"ended_at"`
}
type history struct {
	scope
	Jobs     []job             `json:"jobs"`
	Coverage map[string]string `json:"coverage"`
}
type allocation struct {
	identity
	Kind string `json:"kind"`
}
type allocations struct {
	scope
	Jobs []allocation `json:"jobs"`
}
type report struct {
	scope
	Minutes      map[string]string `json:"observed_minutes"`
	Full         *string           `json:"full_window_minutes"`
	Measured     int               `json:"measured_jobs"`
	Missing      int               `json:"missing_duration_jobs"`
	Conflicts    int               `json:"conflicting_identities"`
	UnknownStart int               `json:"unknown_start_jobs"`
	Gaps         map[string]string `json:"incomplete_days"`
	Cost         *string           `json:"cost"`
}

var utc = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\.[0-9]{1,6})?Z$`)

func instant(value string) (time.Time, error) {
	if !utc.MatchString(value) {
		return time.Time{}, fmt.Errorf("expected UTC timestamp with at most microsecond precision")
	}
	return time.Parse(time.RFC3339Nano, value)
}
func combine(field *string, value string) bool {
	if value == "" {
		return true
	}
	if *field == "" {
		*field = value
	}
	return *field == value
}
func reconcile(rows []job) (job, bool, error) {
	var result job
	var start, end string
	states := map[string]bool{}
	consistent := true
	for _, row := range rows {
		switch row.Status {
		case "completed", "pending", "running", "not_run", "unknown":
		default:
			return job{}, false, fmt.Errorf("invalid history status")
		}
		states[row.Status] = true
		if !combine(&result.Workflow, row.Workflow) {
			consistent = false
		}
		if row.Runner != "unknown" && !combine(&result.Runner, row.Runner) {
			consistent = false
		}
		for _, pair := range []struct {
			source *string
			target *string
		}{{row.Start, &start}, {row.End, &end}} {
			if pair.source == nil {
				continue
			}
			t, err := instant(*pair.source)
			if err != nil {
				return job{}, false, err
			}
			if !combine(pair.target, t.Format(time.RFC3339Nano)) {
				consistent = false
			}
		}
	}
	if start != "" {
		result.Start = &start
	}
	if end != "" {
		result.End = &end
	}
	for _, state := range []string{"completed", "not_run", "running", "pending", "unknown"} {
		if states[state] {
			result.Status = state
			break
		}
	}
	return result, consistent && !(states["not_run"] && (states["completed"] || start != "")), nil
}

func account(h history, a allocations) (report, error) {
	r := report{scope: h.scope, Minutes: map[string]string{}, Gaps: map[string]string{}}
	start, err := instant(h.From)
	if err != nil {
		return r, err
	}
	end, err := instant(h.To)
	if err != nil {
		return r, err
	}
	if !end.After(start) || end.Sub(start) > 31*24*time.Hour {
		return r, fmt.Errorf("window must be positive and at most 31 days")
	}
	if h.scope != a.scope || h.Repo == "" {
		return r, fmt.Errorf("invalid snapshot scope")
	}
	if h.Jobs == nil || a.Jobs == nil {
		return r, fmt.Errorf("missing job inventory")
	}
	for day := start.Truncate(24 * time.Hour); day.Before(end); day = day.AddDate(0, 0, 1) {
		r.Gaps[day.Format(time.DateOnly)] = "missing"
	}
	for day, state := range h.Coverage {
		if _, ok := r.Gaps[day]; !ok {
			return r, fmt.Errorf("day outside window: %s", day)
		}
		switch state {
		case "complete":
			delete(r.Gaps, day)
		case "partial":
			r.Gaps[day] = state
		default:
			return r, fmt.Errorf("invalid day coverage")
		}
	}
	labels := map[identity]string{}
	for _, row := range a.Jobs {
		prior := labels[row.identity]
		if !row.valid(h.Repo) || (row.Kind != "fixed" && row.Kind != "assigned") || (prior != "" && prior != row.Kind) {
			return r, fmt.Errorf("invalid or conflicting allocation")
		}
		labels[row.identity] = row.Kind
	}
	groups := map[identity][]job{}
	for _, row := range h.Jobs {
		if !row.valid(h.Repo) {
			return r, fmt.Errorf("invalid job identity")
		}
		groups[row.identity] = append(groups[row.identity], row)
	}
	for id := range labels {
		if _, ok := groups[id]; !ok {
			return r, fmt.Errorf("allocation absent from history")
		}
	}
	totals := map[string]*big.Rat{"assigned": new(big.Rat), "fixed": new(big.Rat), "unassigned": new(big.Rat), "observed": new(big.Rat)}
	for id, rows := range groups {
		j, consistent, err := reconcile(rows)
		if err != nil {
			return r, err
		}
		if !consistent {
			r.Conflicts++
			continue
		}
		if j.Status == "not_run" {
			continue
		}
		if j.Start == nil {
			r.UnknownStart++
			continue
		}
		began, _ := instant(*j.Start) // reconcile validated and normalized these timestamps.
		if began.Before(start) || !began.Before(end) {
			continue
		}
		if j.Status != "completed" || j.End == nil {
			r.Missing++
			continue
		}
		ended, _ := instant(*j.End)
		if ended.Before(began) {
			r.Missing++
			continue
		}
		duration := big.NewRat(ended.UnixMicro()-began.UnixMicro(), 60_000_000)
		kind := labels[id]
		if kind == "" {
			kind = "unassigned"
		}
		totals[kind].Add(totals[kind], duration)
		totals["observed"].Add(totals["observed"], duration)
		r.Measured++
	}
	for kind, value := range totals {
		r.Minutes[kind] = value.RatString()
	}
	if len(r.Gaps) == 0 && r.Missing+r.UnknownStart+r.Conflicts == 0 {
		v := r.Minutes["observed"]
		r.Full = &v
	}
	return r, nil
}

func readFile(path string, target any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, target)
}
func run(args []string, out io.Writer) error {
	if len(args) != 2 {
		return fmt.Errorf("usage: selfserveaccount HISTORY.json ALLOCATIONS.json")
	}
	var h history
	var a allocations
	if err := readFile(args[0], &h); err != nil {
		return err
	}
	if err := readFile(args[1], &a); err != nil {
		return err
	}
	r, err := account(h, a)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(out)
	encoder.SetIndent("", "  ")
	return encoder.Encode(r)
}
func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// Command savingsaudit exports a single repository's synthetic comparisons.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"reflect"
	"slices"
	"sort"
	"strings"
)

type Event struct {
	Repo       string
	ID         string
	Run        string
	Attempt    int
	Comparison string // fixture-defined key covering revision, workload, runner and unit
	Kind       string // full, selected, or modeled
	Millis     *int64 // total runner time, including all jobs in this attempt
}
type Decision struct {
	Repo, ID, Comparison, Reason                        string
	ExpectedBaselineAttempts, ExpectedCandidateAttempts int
	Baseline, Candidate                                 []string // exhaustive event IDs for the respective runs
}
type Fixture struct {
	Events    []Event
	Decisions []Decision
}
type Row struct {
	Decision                                     Decision
	Provenance                                   string
	Baseline, Candidate                          []Event
	BaselineMillis, CandidateMillis, SavedMillis int64
}
type Report struct {
	Repo            string
	Synthetic       bool
	MillisPerMinute int
	Rows            []Row
}

func present(s string) bool { return s != "" && strings.TrimSpace(s) == s }

func collect(ids []string, expected int, events map[string]Event, comparison string, used map[string]bool) ([]Event, int64, error) {
	if expected < 1 || len(ids) != expected {
		return nil, 0, fmt.Errorf("expected positive attempt count matching evidence: declared %d, found %d IDs", expected, len(ids))
	}
	var rows []Event
	var sum int64
	for _, id := range ids {
		e, ok := events[id]
		if !ok || used[id] || e.Comparison != comparison {
			return nil, 0, fmt.Errorf("missing, reused or incompatible event %q", id)
		}
		used[id] = true
		if len(rows) > 0 && (rows[0].Run != e.Run || rows[0].Kind != e.Kind) {
			return nil, 0, errors.New("mixed run or provenance")
		}
		rows = append(rows, e)
		if *e.Millis > math.MaxInt64-sum {
			return nil, 0, errors.New("duration overflow")
		}
		sum += *e.Millis
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Attempt < rows[j].Attempt })
	for i, e := range rows {
		if e.Attempt != i+1 {
			return nil, 0, fmt.Errorf("incomplete run %q", e.Run)
		}
	}
	return rows, sum, nil
}

func export(repo string, f Fixture) (Report, error) {
	var empty Report
	events := map[string]Event{}
	type attempt struct {
		run string
		n   int
	}
	attempts := map[attempt]string{}
	for _, e := range f.Events {
		if e.Repo != repo {
			continue
		}
		if !present(e.ID) || !present(e.Run) || !present(e.Comparison) || e.Attempt < 1 || e.Millis == nil || *e.Millis < 0 {
			return empty, fmt.Errorf("incomplete event %q", e.ID)
		}
		if old, ok := events[e.ID]; ok && !reflect.DeepEqual(old, e) {
			return empty, fmt.Errorf("conflicting event %q", e.ID)
		}
		key := attempt{e.Run, e.Attempt}
		if id, ok := attempts[key]; ok && id != e.ID {
			return empty, fmt.Errorf("conflicting attempt in %q", e.Run)
		}
		events[e.ID] = e
		attempts[key] = e.ID
	}
	decisions := map[string]Decision{}
	for _, d := range f.Decisions {
		if d.Repo != repo {
			continue
		}
		if !present(d.ID) || !present(d.Reason) || !present(d.Comparison) {
			return empty, errors.New("incomplete decision")
		}
		d.Baseline = slices.Clone(d.Baseline)
		d.Candidate = slices.Clone(d.Candidate)
		sort.Strings(d.Baseline)
		sort.Strings(d.Candidate)
		if old, ok := decisions[d.ID]; ok && !reflect.DeepEqual(old, d) {
			return empty, fmt.Errorf("conflicting decision %q", d.ID)
		}
		decisions[d.ID] = d
	}
	if len(decisions) == 0 {
		return empty, errors.New("missing selection evidence")
	}
	report := Report{Repo: repo, Synthetic: true, MillisPerMinute: 60000}
	used := map[string]bool{}
	for _, d := range decisions {
		b, base, err := collect(d.Baseline, d.ExpectedBaselineAttempts, events, d.Comparison, used)
		if err != nil {
			return empty, err
		}
		c, cost, err := collect(d.Candidate, d.ExpectedCandidateAttempts, events, d.Comparison, used)
		if err != nil {
			return empty, err
		}
		if b[0].Kind != "full" || base == 0 || b[0].Run == c[0].Run {
			return empty, fmt.Errorf("invalid baseline for %q", d.ID)
		}
		provenance := "measured"
		switch c[0].Kind {
		case "selected":
		case "modeled":
			provenance = "estimated"
		default:
			return empty, errors.New("invalid candidate evidence")
		}
		report.Rows = append(report.Rows, Row{d, provenance, b, c, base, cost, base - cost})
	}
	if len(used) != len(events) {
		return empty, errors.New("unreferenced event or retry")
	}
	sort.Slice(report.Rows, func(i, j int) bool { return report.Rows[i].Decision.ID < report.Rows[j].Decision.ID })
	return report, nil
}

func run(args []string, r io.Reader, w io.Writer) error {
	if len(args) != 1 || !present(args[0]) {
		return errors.New("usage: savingsaudit REPO < fixture.json")
	}
	var f Fixture
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&f); err != nil {
		return err
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return errors.New("expected one fixture")
	}
	out, err := export(args[0], f)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(out)
}
func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "unavailable:", err)
		os.Exit(1)
	}
}

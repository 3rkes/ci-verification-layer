// Package fortnight summarizes normalized synthetic shadow evidence in memory.
package fortnight

import (
	"fmt"
	"reflect"
	"sort"
	"time"
)

// Key identifies the decision and its exact revision. IDs are opaque.
type Key struct {
	Repo, PR, Head, Decision string
}

type Decision struct {
	Key
	At       time.Time
	Selected []string // nil is missing, empty is a known empty selection
}

type Attempt struct {
	Test, Outcome, Classification string
	Number                        int
	Duration                      *time.Duration
}

type Run struct {
	Key
	Runner, ID string
	Number     int
}

type Receipt struct {
	Run
	At                 time.Time
	Verified, Complete bool // trusted fixture mapper attests binding and full-suite completeness
	Attempts           []Attempt
}

type Miss struct {
	Run
	Attempt
}

type Summary struct {
	WindowPRs, ComparedPRs []string
	Incomplete             []Key
	Misses                 []Miss
	// Observed sum covers only omitted attempts with supplied durations.
	ObservedOmittedMinutes float64
	MissingDurations       int
	// Estimate covers comparable reports only. Nil means insufficient timing evidence.
	EstimatedWouldSaveMinutes *float64
	MeasuredSavedMinutes      *float64 // shadow never measures realized savings
	Confidence                string
}

func stringsSorted(set map[string]bool) []string {
	list := make([]string, 0, len(set))
	for value := range set {
		list = append(list, value)
	}
	sort.Strings(list)
	return list
}

// Aggregate admits decisions in [start,end) and receipts at or before asOf.
// Conflicting or malformed eligible input returns an error, never a clean report.
func Aggregate(repo string, start, end, asOf time.Time, decisions []Decision, receipts []Receipt) (Summary, error) {
	if repo == "" || start.IsZero() || end.Sub(start) != 14*24*time.Hour || asOf.Before(end) {
		return Summary{}, fmt.Errorf("expected repository, fortnight and cutoff at or after window end")
	}
	selected := make(map[Key]map[string]bool)
	window, compared := make(map[string]bool), make(map[string]bool)
	matched := make(map[Key]bool)
	for _, d := range decisions {
		if d.Repo != repo || d.At.Before(start) || !d.At.Before(end) {
			continue
		}
		if _, exists := selected[d.Key]; exists || d.PR == "" || d.Head == "" || d.Decision == "" {
			return Summary{}, fmt.Errorf("ambiguous or missing decision identity: %v", d.Key)
		}
		window[d.PR] = true
		selected[d.Key] = nil
		if d.Selected != nil {
			tests := make(map[string]bool)
			for _, test := range d.Selected {
				if test == "" {
					return Summary{}, fmt.Errorf("empty selected test in %v", d.Key)
				}
				tests[test] = true
			}
			selected[d.Key] = tests
		}
	}

	s := Summary{Confidence: "unknown"}
	type identity struct {
		test string
		number int
	}
	seen := make(map[Run]map[identity]Attempt)
	for _, r := range receipts {
		tests := selected[r.Key]
		if tests == nil || !r.Verified || !r.Complete || r.At.IsZero() || r.At.After(asOf) || r.Attempts == nil {
			continue
		}
		if r.Runner == "" || r.ID == "" || r.Number < 1 {
			return Summary{}, fmt.Errorf("missing run identity for %v", r.Key)
		}
		rows := make(map[identity]Attempt)
		for _, a := range r.Attempts {
			id := identity{a.Test, a.Number}
			if _, exists := rows[id]; exists || a.Test == "" || a.Number < 1 || (a.Duration != nil && *a.Duration < 0) {
				return Summary{}, fmt.Errorf("invalid attempt in %v", r.Run)
			}
			switch a.Outcome {
			case "passed", "failed", "errored", "skipped":
			default:
				return Summary{}, fmt.Errorf("unknown outcome %q", a.Outcome)
			}
			rows[id] = a
		}
		if prior, ok := seen[r.Run]; ok {
			if !reflect.DeepEqual(prior, rows) {
				return Summary{}, fmt.Errorf("conflicting complete reports for %v", r.Run)
			}
			continue
		}
		seen[r.Run] = rows
		matched[r.Key], compared[r.PR] = true, true
		for _, a := range r.Attempts {
			if tests[a.Test] {
				continue
			}
			if a.Outcome == "failed" || a.Outcome == "errored" {
				s.Misses = append(s.Misses, Miss{r.Run, a})
			}
			if a.Duration == nil {
				s.MissingDurations++
			} else {
				s.ObservedOmittedMinutes += a.Duration.Minutes()
			}
		}
	}
	for _, d := range decisions {
		if d.Repo == repo && !d.At.Before(start) && d.At.Before(end) && !matched[d.Key] {
			s.Incomplete = append(s.Incomplete, d.Key)
		}
	}
	s.WindowPRs, s.ComparedPRs = stringsSorted(window), stringsSorted(compared)
	if len(compared) > 0 && s.MissingDurations == 0 {
		minutes := s.ObservedOmittedMinutes
		s.EstimatedWouldSaveMinutes = &minutes
	}
	return s, nil
}

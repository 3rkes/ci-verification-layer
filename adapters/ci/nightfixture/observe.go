// Package nightfixture normalizes synthetic scheduled-run metadata in memory.
package nightfixture

import (
	"sort"
	"strings"
	"time"
)

const maxRows = 4096

// Binding contains independently supplied identity fields on both inputs.
type Binding struct {
	Repo, WorkflowID, Revision, Runner string
}

type Target struct {
	Binding
	StartUTC, EndUTC string
}

// Candidate is one synthetic producer record. Outcome is optional opaque
// metadata. It participates in redelivery equality and never ranks candidates.
type Candidate struct {
	Binding
	RunID, AttemptID, Event, StartedUTC, Outcome string
}

type Snapshot struct {
	Complete bool
	Rows     []Candidate
}

type State string

const (
	Empty        State = "empty"
	Unique       State = "unique"
	Ambiguous    State = "ambiguous"
	Conflict     State = "conflict"
	Invalid      State = "invalid"
	Insufficient State = "insufficient"
)

type Result struct {
	State    State
	Attempts []Candidate
}

func safeID(s string) bool {
	if len(s) == 0 || len(s) > 256 {
		return false
	}
	for _, c := range s {
		if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' ||
			c >= '0' && c <= '9' || strings.ContainsRune("._/-", c)) {
			return false
		}
	}
	return true
}

func (b Binding) valid() bool {
	return safeID(b.Repo) && safeID(b.WorkflowID) &&
		safeID(b.Revision) && safeID(b.Runner)
}

func utc(s string) (time.Time, bool) {
	const layout = "2006-01-02T15:04:05Z"
	if len(s) != len(layout) {
		return time.Time{}, false
	}
	t, err := time.Parse(layout, s)
	return t, err == nil && t.Format(layout) == s
}

type attemptKey struct {
	repo, run, attempt string
}

// Observe reads one snapshot without retaining state or modifying its rows.
func Observe(target Target, snapshot Snapshot) Result {
	start, startOK := utc(target.StartUTC)
	end, endOK := utc(target.EndUTC)
	if !target.Binding.valid() || !startOK || !endOK ||
		!start.Before(end) || len(snapshot.Rows) > maxRows {
		return Result{State: Invalid}
	}

	seen := make(map[attemptKey]Candidate)
	disputed := make(map[attemptKey]bool)
	incomplete := !snapshot.Complete || snapshot.Rows == nil
	for _, row := range snapshot.Rows {
		fields := []string{row.Repo, row.WorkflowID, row.Revision, row.Runner,
			row.RunID, row.AttemptID, row.Event}
		missing := row.StartedUTC == ""
		for _, field := range fields {
			if field == "" {
				missing = true
			} else if !safeID(field) {
				return Result{State: Invalid}
			}
		}
		if row.Outcome != "" && !safeID(row.Outcome) {
			return Result{State: Invalid}
		}
		if row.StartedUTC != "" {
			if _, ok := utc(row.StartedUTC); !ok {
				return Result{State: Invalid}
			}
		}
		if missing {
			incomplete = true
			continue
		}

		key := attemptKey{row.Repo, row.RunID, row.AttemptID}
		if previous, ok := seen[key]; ok && previous != row {
			disputed[key] = true
		} else {
			seen[key] = row
		}
	}

	attempts := make([]Candidate, 0)
	for key, row := range seen {
		// Canonical whole-second UTC strings sort chronologically.
		if !disputed[key] && row.Binding == target.Binding &&
			row.Event == "schedule" && row.StartedUTC >= target.StartUTC &&
			row.StartedUTC < target.EndUTC {
			attempts = append(attempts, row)
		}
	}
	sort.Slice(attempts, func(i, j int) bool {
		if attempts[i].RunID == attempts[j].RunID {
			return attempts[i].AttemptID < attempts[j].AttemptID
		}
		return attempts[i].RunID < attempts[j].RunID
	})

	state := Unique
	switch {
	case len(disputed) != 0:
		state = Conflict
	case incomplete:
		state = Insufficient
	case len(attempts) == 0:
		state = Empty
	case len(attempts) > 1:
		state = Ambiguous
	}
	return Result{State: state, Attempts: attempts}
}

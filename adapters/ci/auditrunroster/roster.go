// Package auditrunroster reads only in-memory synthetic workflow-run pages.
package auditrunroster

import (
	"strings"
	"time"
)

// Scope binds every page to one snapshot and a half-open attempt interval.
type Scope struct {
	Repository, Snapshot string
	Start, End           time.Time
}

type Run struct {
	ID        int64
	CreatedAt time.Time
}

// Page is an ordered REST fixture envelope. EarlierCovered is affirmative
// terminal evidence that the listing also covers possible retry parents
// created before Start. A creation-window-only listing cannot assert it.
type Page struct {
	Scope                    Scope
	Number, Next             int
	Terminal, EarlierCovered bool
	WorkflowRuns             []Run
}

// Roster holds unique candidate IDs in first-seen order. If Complete is
// false, even an empty prefix is unknown. This is not an attempt count.
type Roster struct {
	IDs      []int64
	Complete bool
}

// ReadRoster inspects at most bound pages, beginning at page one.
// An earlier parent is retained and unresolved because this slice has no
// attempt evidence. Creation time alone cannot exclude an in-window retry.
func ReadRoster(scope Scope, fixturePages []Page, bound int) Roster {
	var result Roster
	if strings.TrimSpace(scope.Repository) == "" || strings.TrimSpace(scope.Snapshot) == "" ||
		scope.Start.IsZero() || !scope.Start.Before(scope.End) || bound <= 0 {
		return result
	}
	seen := make(map[int64]bool)
	unresolved := false
	for i, page := range fixturePages[:min(bound, len(fixturePages))] {
		if page.Number != i+1 || page.Scope != scope || page.WorkflowRuns == nil {
			return result
		}
		for _, run := range page.WorkflowRuns {
			if run.ID <= 0 || run.CreatedAt.IsZero() || !run.CreatedAt.Before(scope.End) {
				return result
			}
			if run.CreatedAt.Before(scope.Start) {
				unresolved = true
			}
			if !seen[run.ID] {
				seen[run.ID] = true
				result.IDs = append(result.IDs, run.ID)
			}
		}
		if page.Terminal {
			result.Complete = page.Next == 0 && i+1 == len(fixturePages) && page.EarlierCovered && !unresolved
			return result
		}
		if page.Next != page.Number+1 || page.EarlierCovered {
			return result
		}
	}
	return result
}

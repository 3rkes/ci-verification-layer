// Package wasteresume models bounded paging over normalized synthetic CI history.
package wasteresume

import "sort"

// All times are UTC Unix seconds. Repo is an immutable synthetic repository ID.
type Scope struct {
	Repo, Traversal          uint64
	Start, End, AsOf, MaxAge int64
}
type Key struct{ Run, Attempt, Job uint64 }

// Row represents a normalized observation with a measured duration in whole seconds.
type Row struct {
	Key
	At, Seconds int64
}
type Page struct {
	Rows     []Row
	Next     int
	Terminal bool
}
type Reason string

const (
	Done           Reason = "complete"
	Pending        Reason = "page_budget"
	Missing        Reason = "unresolved_page"
	Ambiguous      Reason = "ambiguous_page"
	Invalid        Reason = "invalid_input"
	Foreign        Reason = "foreign_checkpoint"
	Stale          Reason = "stale_checkpoint"
	Conflict       Reason = "conflicting_row"
	Bound          Reason = "fixture_bound"
	MaxPages              = 64
	MaxRowsPerPage        = 128
)

// Checkpoint is opaque and process-local. Only a clean page boundary can issue one.
type Checkpoint struct {
	scope Scope
	page  int
	rows  map[Key]Row
}
type Result struct {
	Reason Reason
	Rows   []Row
	Resume *Checkpoint
}

func result(reason Reason, rows map[Key]Row, cp *Checkpoint) Result {
	out := Result{Reason: reason, Resume: cp}
	for _, r := range rows {
		out.Rows = append(out.Rows, r)
	}
	sort.Slice(out.Rows, func(i, j int) bool {
		a, b := out.Rows[i], out.Rows[j]
		if a.Run != b.Run {
			return a.Run < b.Run
		}
		if a.Attempt != b.Attempt {
			return a.Attempt < b.Attempt
		}
		return a.Job < b.Job
	})
	return out
}

// Read consumes numbered fixture pages starting at one. A retry supplies the
// remaining pages and the checkpoint returned by a previous Read.
func Read(s Scope, pages map[int]Page, budget int, cp *Checkpoint) Result {
	if s.Repo == 0 || s.Traversal == 0 || s.Start < 0 || s.End <= s.Start || s.AsOf < s.End || s.MaxAge < 0 || budget < 1 || budget > MaxPages {
		return Result{Reason: Invalid}
	}
	page := 1
	rows := make(map[Key]Row)
	if cp != nil {
		old := cp.scope
		if old.Repo != s.Repo || old.Traversal != s.Traversal || old.Start != s.Start || old.End != s.End || old.MaxAge != s.MaxAge {
			return Result{Reason: Foreign}
		}
		if s.AsOf < old.AsOf || s.AsOf-old.AsOf > s.MaxAge {
			return Result{Reason: Stale}
		}
		page = cp.page
		for k, r := range cp.rows {
			rows[k] = r
		}
	} else {
		cp = &Checkpoint{scope: s, page: page}
	}
	for step := 0; step < budget; step++ {
		p, ok := pages[page]
		if !ok {
			return result(Missing, rows, cp)
		}
		if len(p.Rows) > MaxRowsPerPage {
			return result(Bound, rows, nil)
		}
		if p.Terminal && p.Next != 0 || !p.Terminal && p.Next != 0 && p.Next != page+1 {
			return result(Ambiguous, rows, nil)
		}
		additions := make(map[Key]Row)
		invalid := false
		quarantine := make(map[Key]bool)
		for _, r := range p.Rows {
			if r.Run == 0 || r.Attempt == 0 || r.Job == 0 {
				invalid = true
				continue
			}
			if r.At < s.Start || r.At >= s.End || r.Seconds < 0 {
				invalid = true
				quarantine[r.Key] = true
				continue
			}
			if old, ok := rows[r.Key]; ok && old != r {
				quarantine[r.Key] = true
			}
			if old, ok := additions[r.Key]; ok && old != r {
				quarantine[r.Key] = true
			}
			additions[r.Key] = r
		}
		if !invalid && len(quarantine) == 0 && !p.Terminal && p.Next == 0 {
			return result(Missing, rows, cp)
		}
		for k, r := range additions {
			rows[k] = r
		}
		for k := range quarantine {
			delete(rows, k)
		}
		if invalid {
			return result(Invalid, rows, nil)
		}
		if len(quarantine) > 0 {
			return result(Conflict, rows, nil)
		}
		if p.Terminal {
			return result(Done, rows, nil)
		}
		if page == MaxPages {
			return result(Bound, rows, nil)
		}
		page = p.Next
		// Keep the original issue time across retries. Each returned checkpoint owns
		// its map, and a later Read copies it before processing more input.
		cp = &Checkpoint{scope: cp.scope, page: page, rows: rows}
	}
	return result(Pending, rows, cp)
}

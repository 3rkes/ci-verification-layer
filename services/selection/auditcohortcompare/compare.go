// Package auditcohortcompare summarizes normalized synthetic evidence offline.
package auditcohortcompare

import (
	"slices"
	"time"
)

type Cohort string

const (
	Agent    Cohort = "agent-marked"
	Unmarked Cohort = "not-agent-marked"
	Unknown  Cohort = "unknown"
)

// Key identifies a PR within one comparison window and repository.
type Key struct{ Scope, PR string }
type Endpoint struct {
	Key Key
	At  time.Time
}

// Each non-nil enrichment represents verified evidence only. A nil rerun
// verdict differs from an explicit negative. Hints never count as evidence.
type Run struct {
	Actor, Branch  string
	RepeatObserved *bool
	VerifiedRerun  *bool
}
type Pull struct {
	Link          Key
	Merged        *Key
	TrustedAuthor *Key
	Mark          Cohort
	Start, End    *Endpoint
	Runs          []Run
}

type Fraction struct{ Yes, Total int }

func (f *Fraction) add(v *bool) {
	if v != nil {
		f.Total++
		if *v {
			f.Yes++
		}
	}
}

type Distribution struct{ Median, P90 time.Duration }
type Sample struct {
	PRs, ElapsedN, Missing int
	Elapsed                *Distribution
}
type Report struct {
	LinkedRuns, KnownAuthors     Fraction
	RepeatSignal, VerifiedReruns Fraction
	Cohorts                      map[Cohort]Sample
	Note                         string
}

func classify(p Pull) Cohort {
	if p.Merged != nil && *p.Merged == p.Link && p.TrustedAuthor != nil && *p.TrustedAuthor == p.Link &&
		(p.Mark == Agent || p.Mark == Unmarked) {
		return p.Mark
	}
	return Unknown
}

func elapsed(p Pull) (time.Duration, bool) {
	for _, e := range []*Endpoint{p.Start, p.End} {
		if e == nil || e.Key != p.Link || e.At.IsZero() {
			return 0, false
		}
	}
	d := p.End.At.Sub(p.Start.At)
	return d, d >= 0 && p.Start.At.Add(d).Equal(p.End.At)
}

// Summarize accepts one normalized group per linked PR, plus unlinked
// groups with empty keys. Runs are unique across groups. Link coverage
// uses all runs, authorship uses distinct linked PRs, and each run signal
// uses only rows with an explicit observation for that signal.
func Summarize(scope string, pulls []Pull) Report {
	r := Report{Cohorts: map[Cohort]Sample{Agent: {}, Unmarked: {}, Unknown: {}}, Note: "insufficient evidence"}
	times := map[Cohort][]time.Duration{}
	counts := map[Key]int{}
	for _, p := range pulls {
		if len(p.Runs) > 0 {
			counts[p.Link]++
		}
	}
	seen := map[Key]bool{}
	for _, p := range pulls {
		r.LinkedRuns.Total += len(p.Runs)
		for _, run := range p.Runs {
			r.RepeatSignal.add(run.RepeatObserved)
			r.VerifiedReruns.add(run.VerifiedRerun)
		}
		if len(p.Runs) == 0 || scope == "" || p.Link.Scope != scope || p.Link.PR == "" {
			continue
		}
		r.LinkedRuns.Yes += len(p.Runs)
		if seen[p.Link] {
			continue
		}
		seen[p.Link] = true
		r.KnownAuthors.Total++
		c := classify(p)
		if counts[p.Link] != 1 {
			c = Unknown
		}
		s := r.Cohorts[c]
		s.PRs++
		if c != Unknown {
			r.KnownAuthors.Yes++
			if d, ok := elapsed(p); ok {
				times[c] = append(times[c], d)
			}
		}
		r.Cohorts[c] = s
	}
	for c, s := range r.Cohorts {
		ds := times[c]
		n := len(ds)
		s.ElapsedN, s.Missing = n, s.PRs-n
		if n > 0 {
			slices.Sort(ds)
			lo, hi := ds[(n-1)/2], ds[n/2]
			s.Elapsed = &Distribution{Median: lo + (hi-lo)/2, P90: ds[n-1-n/10]}
		}
		r.Cohorts[c] = s
	}
	// Compare medians only with complete linkage, membership and paired
	// endpoints in both nonempty cohorts. Sample sizes may differ.
	a, b := r.Cohorts[Agent], r.Cohorts[Unmarked]
	if r.LinkedRuns.Yes == r.LinkedRuns.Total && r.Cohorts[Unknown].PRs == 0 &&
		a.Missing == 0 && b.Missing == 0 && a.Elapsed != nil && b.Elapsed != nil {
		r.Note = "no observed increase"
		if a.Elapsed.Median > b.Elapsed.Median {
			r.Note = "observed longer elapsed"
		}
	}
	return r
}

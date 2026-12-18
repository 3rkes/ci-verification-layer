package auditcohortcompare

import (
	"testing"
	"time"
)

func verdict(v bool) *bool { return &v }

func TestTierOneNoCohortClaim(t *testing.T) {
	r := Summarize("fixture", []Pull{
		{Link: Key{"fixture", "a"}, Mark: Agent, Runs: []Run{{Actor: "agent", RepeatObserved: verdict(false)}, {Branch: "bot", RepeatObserved: verdict(true)}}},
		{Runs: []Run{{Actor: "agent"}}},
	})
	if r.LinkedRuns != (Fraction{2, 3}) || r.KnownAuthors != (Fraction{0, 1}) ||
		r.RepeatSignal != (Fraction{1, 2}) || r.VerifiedReruns != (Fraction{}) ||
		r.Cohorts[Unknown] != (Sample{PRs: 1, Missing: 1}) || r.Cohorts[Agent].PRs+r.Cohorts[Unmarked].PRs != 0 ||
		r.Note != "insufficient evidence" {
		t.Fatalf("%+v", r)
	}
}

func verified(id string, c Cohort, minutes int) Pull {
	key := Key{"fixture", id}
	start := time.Unix(100, 0)
	return Pull{Link: key, Merged: &key, TrustedAuthor: &key, Mark: c,
		Start: &Endpoint{key, start}, End: &Endpoint{key, start.Add(time.Duration(minutes) * time.Minute)}, Runs: []Run{{}}}
}

func TestVerifiedElapsedCohorts(t *testing.T) {
	rows := []Pull{verified("x", Unmarked, 5), verified("y", Unmarked, 5)}
	for i, m := range []int{10, 2, 9, 4, 7, 1, 6, 3, 8, 5} {
		rows = append(rows, verified(string(rune('a'+i)), Agent, m))
	}
	rows[0].Runs = []Run{{RepeatObserved: verdict(true), VerifiedRerun: verdict(false)}, {RepeatObserved: verdict(true)}}
	rows[1].Runs = []Run{{RepeatObserved: verdict(false), VerifiedRerun: verdict(true)}}
	r := Summarize("fixture", rows)
	a, b := r.Cohorts[Agent], r.Cohorts[Unmarked]
	if r.Note != "observed longer elapsed" || r.LinkedRuns != (Fraction{13, 13}) || r.KnownAuthors != (Fraction{12, 12}) ||
		r.RepeatSignal != (Fraction{2, 3}) || r.VerifiedReruns != (Fraction{1, 2}) ||
		a.PRs != 10 || a.ElapsedN != 10 || a.Missing != 0 || a.Elapsed == nil || *a.Elapsed != (Distribution{330 * time.Second, 9 * time.Minute}) ||
		b.PRs != 2 || b.ElapsedN != 2 || b.Missing != 0 || b.Elapsed == nil || *b.Elapsed != (Distribution{5 * time.Minute, 5 * time.Minute}) {
		t.Fatalf("%+v", r)
	}
	rows[0] = verified("x", Unmarked, 6)
	if got := Summarize("fixture", rows).Note; got != "no observed increase" {
		t.Fatal(got)
	}
	rows[0].End = nil
	r = Summarize("fixture", rows)
	b = r.Cohorts[Unmarked]
	if r.Note != "insufficient evidence" || b.Missing != 1 || b.ElapsedN != 1 || b.PRs != 2 || b.Elapsed == nil || b.Elapsed.Median != 5*time.Minute {
		t.Fatalf("%+v", r)
	}
}

func TestEvidenceBinding(t *testing.T) {
	other := Key{"elsewhere", "a"}
	for name, change := range map[string]func(*Pull){
		"merge":     func(p *Pull) { p.Merged = &other },
		"author":    func(p *Pull) { p.TrustedAuthor = &other },
		"start":     func(p *Pull) { p.Start.Key = other },
		"end":       func(p *Pull) { p.End.Key.PR = "b" },
		"backwards": func(p *Pull) { p.End.At = p.Start.At.Add(-time.Second) },
		"missing":   func(p *Pull) { p.Start = nil },
	} {
		p := verified("a", Agent, 10)
		change(&p)
		r := Summarize("fixture", []Pull{p, verified("b", Unmarked, 1)})
		if r.Note != "insufficient evidence" || r.Cohorts[Agent].Elapsed != nil {
			t.Errorf("%s: %+v", name, r)
		}
	}
}

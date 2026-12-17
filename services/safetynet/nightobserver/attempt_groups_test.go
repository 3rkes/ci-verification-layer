package nightobserver

import (
	"reflect"
	"slices"
	"testing"

	"github.com/3rkes/ci-verification-layer/api/adapter"
)

func TestGroupObservedMissesByExactAttempt(t *testing.T) {
	a := adapter.Attempt{Repo: "repo", HeadSHA: "head", Runner: "go", RunID: "run", RunAttemptID: "2"}
	b, c, d, e, f := a, a, a, a, a
	b.RunAttemptID = "1"
	c.HeadSHA = "other"
	d.Repo = "other"
	e.Runner = "pytest"
	f.RunID = "other"

	rows := []Miss{
		{a, omittedAlias, 2},
		{b, omittedAlias, 2},
		{c, omittedAlias, 2},
		{a, omittedAlias, 1},
		{d, omittedAlias, 2},
		{e, omittedAlias, 2},
		{f, omittedAlias, 2},
		{b, "another", 1},
		{a, omittedAlias, 2},
	}
	final := len(rows)
	r := Receipt{Candidates: []adapter.Attempt{b, a}, ObservedMisses: slices.Clone(rows), FinalMisses: &final}
	want := []AttemptGroup{
		{a, []Miss{rows[0], rows[3], rows[8]}},
		{b, []Miss{rows[1], rows[7]}},
		{c, []Miss{rows[2]}},
		{d, []Miss{rows[4]}},
		{e, []Miss{rows[5]}},
		{f, []Miss{rows[6]}},
	}
	got := GroupObservedMisses(r)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("groups = %#v, want %#v", got, want)
	}
	count := 0
	for _, group := range got {
		count += len(group.Misses)
		group.Misses[0].TestID = "changed"
	}
	got[0].Attempt.HeadSHA = "changed"
	if count != len(rows) {
		t.Fatalf("grouped %d of %d rows", count, len(rows))
	}
	if !slices.Equal(r.ObservedMisses, rows) || !slices.Equal(r.Candidates, []adapter.Attempt{b, a}) || *r.FinalMisses != len(rows) {
		t.Fatal("receipt changed")
	}
}

func TestGroupObservedMissesPending(t *testing.T) {
	r := Receipt{Candidates: []adapter.Attempt{{RunID: "pending"}}}
	if got := GroupObservedMisses(r); len(got) != 0 || r.FinalMisses != nil {
		t.Fatalf("pending receipt yielded groups %v or a final count", got)
	}
	r.ObservedMisses = []Miss{{r.Candidates[0], omittedAlias, 1}}
	if got := GroupObservedMisses(r); len(got) != 1 || r.FinalMisses != nil {
		t.Fatalf("pending evidence lost or finalized: %v", got)
	}
}

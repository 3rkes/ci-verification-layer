package nightobserver

import (
	"encoding/json"
	"reflect"
	"testing"
)

func requireAttemptReport(t *testing.T, r Receipt, want AttemptReport) AttemptReport {
	t.Helper()
	got := ReportAttempts(r)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("report = %#v, want %#v", got, want)
	}
	return got
}

func TestReportAttemptsOutstandingAndVerifiedZero(t *testing.T) {
	o, f, v := fixture(t)
	requireAttemptReport(t, check(t, o, f, 0, 0, false), AttemptReport{})

	v.results.Events = []json.RawMessage{row(v.a, selectedAlias, 1, "passed")}
	f.runs = []run{v}
	want := AttemptReport{Rows: []AttemptRow{{Attempt: v.a}}}
	requireAttemptReport(t, check(t, o, f, 1, 0, false), want)

	v.results.Events = append(v.results.Events, row(v.a, omittedAlias, 1, "passed"))
	f.runs = []run{v}
	f.terminals = []Terminal{f.fixed(v.a, Occurrence{selectedAlias, 1}, Occurrence{omittedAlias, 1})}
	zero := 0
	want.FinalMisses = &zero
	requireAttemptReport(t, check(t, o, f, 1, 0, true), want)
}

func TestReportAttemptsRetriesAndLateCandidate(t *testing.T) {
	const other = "civ_33333333333333333333333333333333"
	_, f, v := fixture(t)
	f.inv.TestIDs = append(f.inv.TestIDs, other)
	o, err := New(f.target, f.inv, []string{selectedAlias})
	if err != nil {
		t.Fatal(err)
	}

	a := v.a
	retry := row(a, omittedAlias, 2, "failed")
	v.results.Events = []json.RawMessage{
		retry, row(a, selectedAlias, 1, "failed"), retry,
		row(a, other, 1, "error"), row(a, omittedAlias, 1, "failed"),
	}
	f.runs = []run{v, v}
	f.terminals = []Terminal{f.fixed(a, Occurrence{selectedAlias, 1},
		Occurrence{omittedAlias, 1}, Occurrence{omittedAlias, 2}, Occurrence{other, 1})}
	total := 3
	first := AttemptRow{
		Attempt:            a,
		Misses:             []Miss{{a, omittedAlias, 2}, {a, other, 1}, {a, omittedAlias, 1}},
		ObservedExecutions: 3,
		DistinctTests:      2,
	}
	want := AttemptReport{Rows: []AttemptRow{first}, FinalMisses: &total}
	r := check(t, o, f, 1, 3, true)
	got := requireAttemptReport(t, r, want)
	got.Rows[0].Attempt.RunID = "changed"
	got.Rows[0].Misses[0].TestID = "changed"
	*got.FinalMisses = 99
	requireAttemptReport(t, r, want)
	requireAttemptReport(t, check(t, o, f, 1, 3, true), want)

	// Only the newly discovered attempt is delivered on this poll.
	b := a
	b.RunAttemptID = "another"
	v.a, v.results.Attempt = b, b
	v.results.Events = []json.RawMessage{
		row(b, selectedAlias, 1, "passed"), row(b, omittedAlias, 1, "passed"), row(b, other, 1, "passed"),
	}
	f.runs = []run{v}
	f.terminals = []Terminal{f.fixed(b, Occurrence{selectedAlias, 1}, Occurrence{omittedAlias, 1}, Occurrence{other, 1})}
	requireAttemptReport(t, check(t, o, f, 2, 3, false), AttemptReport{
		Rows: []AttemptRow{first, {Attempt: b}},
	})
	requireAttemptReport(t, r, want)
}

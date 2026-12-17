package wasteflake

import (
	"math"
	"reflect"
	"testing"
)

func TestAttemptResultReconciliation1284(t *testing.T) {
	scope := JobScope{Repo: "synthetic", HeadSHA: "head", RunID: "run", RunAttemptID: "run-1", JobID: "job-1284"}
	ms := func(n int64) *int64 { return &n }
	event := func(id string, attempt int, result string, duration *int64) Observation {
		return Observation{Key: Key{Repo: scope.Repo, HeadSHA: scope.HeadSHA, RunID: scope.RunID, RunAttemptID: scope.RunAttemptID, Runner: "go", TestID: id, TestAttempt: attempt}, Result: result, DurationMS: duration}
	}

	// Eligible milliseconds after resolving deliveries (M = MaxInt64).
	//              failed       passed    other   total
	// first        11 or M-20   0         nil     11 or M-20
	// later        13 + 5       nil       17      35
	// total        29 or M-2    0         17      46 or M+15
	for _, tc := range []struct {
		name                   string
		firstFail, failedTotal int64
		overall                FlakyResultTime
		ledgerMS               *int64
	}{
		{"mixed_matrix", 11, 29, FlakyResultTime{Count: 7, Untimed: 2, Status: SubtotalMeasured, KnownFlakyMS: ms(46)}, ms(46)},
		{"global_overflow", math.MaxInt64 - 20, math.MaxInt64 - 2, FlakyResultTime{Count: 7, Untimed: 2, Status: SubtotalOverflow}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := event("a", 1, "failed", ms(tc.firstFail))
			b := event("b", 1, "passed", ms(0))
			c := event("c", 1, "skipped", nil)
			d := event("b", 2, "failed", ms(13))
			e := event("a", 2, "passed", nil)
			f := event("c", 3, "skipped", ms(17))
			g := event("d", 2, "failed", ms(5))
			x := event("conflict", 2, "failed", ms(101))
			y := event("conflict", 2, "passed", ms(103))
			stable := event("stable", 1, "passed", ms(107))
			events := JobEvents{Scope: scope, Events: []Observation{a, b, c, d, e, f, g, a, x, y, stable}}
			labels := JobClassifications{Scope: scope, Labels: map[Key]string{
				a.Key: "flaky", b.Key: "flaky", c.Key: "flaky", d.Key: "flaky", e.Key: "flaky", f.Key: "flaky", g.Key: "flaky", x.Key: "flaky", stable.Key: "non_flaky",
			}}
			wantLedger := Report{Incomplete: true, KnownFlakyMS: tc.ledgerMS, Entries: map[Key]*Entry{
				a.Key:      {Observations: []Observation{a}, Redeliveries: 1},
				b.Key:      {Observations: []Observation{b}},
				c.Key:      {Observations: []Observation{c}},
				d.Key:      {Observations: []Observation{d}},
				e.Key:      {Observations: []Observation{e}},
				f.Key:      {Observations: []Observation{f}},
				g.Key:      {Observations: []Observation{g}},
				x.Key:      {Observations: []Observation{x, y}},
				stable.Key: {Observations: []Observation{stable}},
			}}
			wantAttempts := FlakyAttemptTimes{
				First: AttemptTime{Occurrences: 3, Untimed: 1, Status: SubtotalMeasured, KnownFlakyMS: ms(tc.firstFail)},
				Later: AttemptTime{Occurrences: 4, Untimed: 1, Status: SubtotalMeasured, KnownFlakyMS: ms(35)},
			}
			wantResults := FlakyResultSummary{
				Failed:  FlakyResultTime{Count: 3, Status: SubtotalMeasured, KnownFlakyMS: ms(tc.failedTotal)},
				Passed:  FlakyResultTime{Count: 2, Untimed: 1, Status: SubtotalMeasured, KnownFlakyMS: ms(0)},
				Other:   FlakyResultTime{Count: 2, Untimed: 1, Status: SubtotalMeasured, KnownFlakyMS: ms(17)},
				Overall: tc.overall, Incomplete: true,
			}
			ledger, attempts, err := AttributeJobAttempts(scope, events, labels)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(ledger, wantLedger) {
				t.Errorf("ledger = %+v, want %+v", ledger, wantLedger)
			}
			if !reflect.DeepEqual(attempts, wantAttempts) {
				t.Errorf("attempts = %+v, want %+v", attempts, wantAttempts)
			}
			results, err := SummarizeFlakyResults(scope, events, labels)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(results, wantResults) {
				t.Errorf("results = %+v, want %+v", results, wantResults)
			}
		})
	}
}

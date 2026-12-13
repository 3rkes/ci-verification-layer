package savingsmeter

import (
	"math"
	"testing"
)

func pair() (Run, Run) {
	scope := Scope{"fixture", "revision-a", "suite-a", "linux-small", "runner-seconds", "per-workflow-run"}
	return Run{"selected-a", "selected", scope, 1, []Attempt{{1, 7, Measured}}},
		Run{"full-a", "full", scope, 1, []Attempt{{1, 10, Measured}}}
}

func refused(t *testing.T, selected Run, candidates ...Run) {
	t.Helper()
	got := Compare(selected, candidates)
	if got.State != Unavailable || got.Reason == "" || got.Amounts != nil || got.Scope != selected.Scope {
		t.Fatalf("expected unavailable, got %+v", got)
	}
}

func TestRetriesAndEvidence(t *testing.T) {
	for _, unit := range []string{"runner-seconds", "runner-minutes"} {
		for _, s := range []State{Estimated, Measured} {
			for _, b := range []State{Estimated, Measured} {
				selected, full := pair()
				selected.Scope.Unit, full.Scope.Unit = unit, unit
				selected.ExpectedAttempts = 2
				selected.Attempts = []Attempt{{2, 7, s}, {1, 7, Measured}, {2, 7, s}}
				full.Attempts[0].State = b
				got := Compare(selected, []Run{full})
				want := Amounts{Operand{full.ID, 10, b}, Operand{selected.ID, 14, s}, -4}
				state := Measured
				if b == Estimated || s == Estimated {
					state = Estimated
				}
				if got.Amounts == nil || *got.Amounts != want || got.State != state || got.Scope != selected.Scope {
					t.Fatalf("comparison %+v, amounts %+v", got, got.Amounts)
				}
			}
		}
	}
}

func TestComparableBaseline(t *testing.T) {
	selected, full := pair()
	refused(t, selected)
	second := full
	second.ID = "full-b"
	refused(t, selected, full, second)
	second.ID = selected.ID
	refused(t, selected, second)
	second.ID = " "
	refused(t, selected, second)
	refused(t, selected, selected)
	for _, mutate := range []func(*Scope){
		func(s *Scope) { s.Repository = "other" }, func(s *Scope) { s.Revision = "other" },
		func(s *Scope) { s.Suite = "other" }, func(s *Scope) { s.RunnerClass = "other" },
		func(s *Scope) { s.Unit = "runner-minutes" }, func(s *Scope) { s.Denominator = "per-job" },
	} {
		other := full
		other.ID = "other"
		mutate(&other.Scope)
		refused(t, selected, other)
		for _, candidates := range [][]Run{{other, full}, {full, other}} {
			got := Compare(selected, candidates)
			if got.Amounts == nil || got.Amounts.Baseline.RunID != full.ID || got.Amounts.Delta != 3 {
				t.Fatal(got)
			}
		}
	}
	for _, mutate := range []func(*Scope){func(s *Scope) { s.Suite = " " }, func(s *Scope) { s.Unit = "USD" }, func(s *Scope) { s.Denominator = "" }} {
		s, f := pair()
		mutate(&s.Scope)
		f.Scope = s.Scope
		refused(t, s, f)
	}
}

func TestInvalidAttemptsOnEitherSide(t *testing.T) {
	a := Attempt{1, 7, Measured}
	for name, rows := range map[string][]Attempt{
		"missing": nil, "gap": {{2, 7, Measured}}, "negative": {{1, -1, Measured}},
		"unavailable": {{1, 0, Unavailable}}, "unknown state": {{1, 0, ""}},
		"amount conflict after duplicate":   {a, a, {1, 8, Measured}},
		"state conflict between duplicates": {a, {1, 7, Estimated}, a},
		"conflict before duplicates":        {{1, 8, Measured}, a, a},
	} {
		t.Run(name, func(t *testing.T) {
			s, f := pair()
			s.Attempts = rows
			refused(t, s, f)
			s, f = pair()
			f.Attempts = rows
			refused(t, s, f)
		})
	}
	s, f := pair()
	s.ExpectedAttempts = 2
	refused(t, s, f)
	s.ExpectedAttempts = 0
	s.Attempts = nil
	refused(t, s, f)
}

func TestOverflowAndSignedBoundaries(t *testing.T) {
	for _, baseline := range []bool{false, true} {
		s, f := pair()
		s.Attempts[0].Amount = 0
		f.Attempts[0].Amount = 0
		equal := Compare(s, []Run{f})
		if equal.Amounts == nil || equal.Amounts.Delta != 0 {
			t.Fatal(equal)
		}
		large := &s
		want := int64(-math.MaxInt64)
		if baseline {
			large = &f
			want = math.MaxInt64
		}
		max := Attempt{1, math.MaxInt64, Measured}
		large.Attempts = []Attempt{max, max}
		got := Compare(s, []Run{f})
		if got.Amounts == nil || got.Amounts.Delta != want {
			t.Fatal(got)
		}
		large.ExpectedAttempts = 2
		large.Attempts = append(large.Attempts, Attempt{2, 1, Measured})
		refused(t, s, f)
	}
}

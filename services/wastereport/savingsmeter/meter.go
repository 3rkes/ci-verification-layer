// Package savingsmeter compares synthetic run manifests without I/O.
package savingsmeter

import (
	"math"
	"strings"
)

type State string

const (
	Measured    State = "measured"
	Estimated   State = "estimated"
	Unavailable State = "unavailable"
)

type Scope struct {
	Repository, Revision, Suite, RunnerClass, Unit, Denominator string
}

func (s Scope) valid() bool {
	for _, label := range []string{s.Repository, s.Revision, s.Suite, s.RunnerClass} {
		if strings.TrimSpace(label) == "" {
			return false
		}
	}
	return (s.Unit == "runner-seconds" || s.Unit == "runner-minutes") && s.Denominator == "per-workflow-run"
}

type Attempt struct {
	Number int
	Amount int64
	State  State
}

type Run struct {
	ID, Mode         string
	Scope            Scope
	ExpectedAttempts int
	Attempts         []Attempt
}

type Operand struct {
	RunID  string
	Amount int64
	State  State
}

type Amounts struct {
	Baseline, Selected Operand
	Delta              int64
}

type Comparison struct {
	Scope   Scope
	State   State
	Reason  string
	Amounts *Amounts // nil when unavailable
}

func total(run Run) (Operand, string) {
	result := Operand{RunID: run.ID, State: Measured}
	seen := make(map[int]Attempt)
	for _, row := range run.Attempts {
		if row.Number < 1 || row.Number > run.ExpectedAttempts || row.Amount < 0 ||
			(row.State != Measured && row.State != Estimated) {
			return Operand{}, "invalid attempt evidence"
		}
		if prior, ok := seen[row.Number]; ok {
			if prior != row {
				return Operand{}, "conflicting attempt evidence"
			}
			continue
		}
		if row.Amount > math.MaxInt64-result.Amount {
			return Operand{}, "attempt total exceeds int64"
		}
		seen[row.Number] = row
		result.Amount += row.Amount
		if row.State == Estimated {
			result.State = Estimated
		}
	}
	if run.ExpectedAttempts < 1 || len(seen) != run.ExpectedAttempts {
		return Operand{}, "incomplete attempt coverage"
	}
	return result, ""
}

// Compare requires exactly one full-suite candidate with the selected run's scope.
func Compare(selected Run, candidates []Run) Comparison {
	result := Comparison{Scope: selected.Scope, State: Unavailable}
	if selected.Mode != "selected" || strings.TrimSpace(selected.ID) == "" || !selected.Scope.valid() {
		result.Reason = "invalid selected run or scope"
		return result
	}
	var baseline *Run
	for i := range candidates {
		run := &candidates[i]
		if run.Mode != "full" || run.Scope != selected.Scope {
			continue
		}
		if baseline != nil {
			result.Reason = "ambiguous baseline"
			return result
		}
		baseline = run
	}
	if baseline == nil {
		result.Reason = "missing comparable baseline"
		return result
	}
	if strings.TrimSpace(baseline.ID) == "" || baseline.ID == selected.ID {
		result.Reason = "invalid baseline identity"
		return result
	}
	full, reason := total(*baseline)
	if reason != "" {
		result.Reason = "baseline: " + reason
		return result
	}
	actual, reason := total(selected)
	if reason != "" {
		result.Reason = "selected: " + reason
		return result
	}
	result.State = Measured
	if full.State == Estimated || actual.State == Estimated {
		result.State = Estimated
	}
	// Both totals are between zero and MaxInt64, so the signed difference fits.
	result.Amounts = &Amounts{Baseline: full, Selected: actual, Delta: full.Amount - actual.Amount}
	return result
}

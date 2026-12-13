// All reports, scopes, durations, and observations in this fixture are synthetic.
package windowcomparefixture

import (
	"math/big"
	"testing"
)

type syntheticReport struct {
	scope            string
	days             int
	complete         bool
	denominatorKnown bool
	observedSeconds  int64
}

// compare returns the signed change in observed seconds and its percentage of
// the baseline. A nil result means the evidence cannot support that quantity.
func compare(before, after syntheticReport) (*int64, *big.Rat) {
	if before.scope == "" || before.scope != after.scope ||
		before.days <= 0 || before.days != after.days ||
		!before.complete || !after.complete ||
		!before.denominatorKnown || !after.denominatorKnown ||
		before.observedSeconds < 0 || after.observedSeconds < 0 {
		return nil, nil
	}
	delta := after.observedSeconds - before.observedSeconds
	if before.observedSeconds == 0 {
		return &delta, nil
	}
	ratio := big.NewRat(delta, before.observedSeconds)
	return &delta, ratio.Mul(ratio, big.NewRat(100, 1))
}

func TestSyntheticObservedChange(t *testing.T) {
	for _, tc := range []struct {
		name          string
		before, after int64
		delta         int64
		percent       string // exact rational in percent units, empty when undefined
	}{
		{"decrease", 100, 75, -25, "-25"},
		{"increase", 75, 100, 25, "100/3"},
		{"verified zero baseline", 0, 75, 75, ""},
		{"both verified zero", 0, 0, 0, ""},
		{"decrease to zero", 75, 0, -75, "-100"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := syntheticReport{scope: "synthetic/unit-tests", days: 30, complete: true, denominatorKnown: true, observedSeconds: tc.before}
			after := before
			after.observedSeconds = tc.after
			delta, percent := compare(before, after)
			if delta == nil {
				t.Fatal("missing observed change")
			}
			if *delta != tc.delta {
				t.Errorf("observed change = %d seconds, want %d", *delta, tc.delta)
			}
			got := ""
			if percent != nil {
				got = percent.RatString()
			}
			if got != tc.percent {
				t.Errorf("percentage = %q, want %q", got, tc.percent)
			}
		})
	}
}

func TestSyntheticIncompatibleEvidence(t *testing.T) {
	base := syntheticReport{scope: "synthetic/unit-tests", days: 30, complete: true, denominatorKnown: true, observedSeconds: 100}
	for _, tc := range []struct {
		name   string
		change func(*syntheticReport)
	}{
		{"changed scope", func(r *syntheticReport) { r.scope = "synthetic/integration-tests" }},
		{"different duration", func(r *syntheticReport) { r.days = 29 }},
		{"partial capture", func(r *syntheticReport) { r.complete = false }},
		{"unknown denominator", func(r *syntheticReport) { r.denominatorKnown = false }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			other := base
			other.observedSeconds = 75
			tc.change(&other)
			for _, pair := range [][2]syntheticReport{{base, other}, {other, base}} {
				if delta, percent := compare(pair[0], pair[1]); delta != nil || percent != nil {
					t.Errorf("unsupported comparison returned delta %v and percentage %v", delta, percent)
				}
			}
		})
	}
}

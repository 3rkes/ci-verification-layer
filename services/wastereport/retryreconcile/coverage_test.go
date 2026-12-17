package retryreconcile

import (
	"math/big"
	"testing"
)

func checkCoverage(t *testing.T, rows []Row, traversal, roster bool, want Coverage) {
	t.Helper()
	got, err := DisplayCoverage(rows, traversal, roster)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("missing coverage")
	}
	check := func(name string, actual, expected *big.Rat) {
		t.Helper()
		if actual == nil || expected == nil {
			if actual == expected {
				return
			}
		} else if actual.Cmp(expected) == 0 {
			return
		}
		t.Errorf("%s = %v, want %v minutes", name, actual, expected)
	}
	check("observed", got.Observed, want.Observed)
	check("observed retry", got.ObservedRetry, want.ObservedRetry)
	check("retry lower bound", got.RetryLower, want.RetryLower)
	check("full window", got.FullWindow, want.FullWindow)
	check("full window retry", got.FullWindowRetry, want.FullWindowRetry)
}

func TestDisplayCoverageWitnessLoss(t *testing.T) {
	rows := []Row{
		{"build", First, big.NewRat(61, 60)},
		{"repeat", Retry, big.NewRat(2, 60)},
		{"pending", Unknown, nil},
		{"interrupted", Retry, nil},
	}
	total, retry := big.NewRat(63, 60), big.NewRat(2, 60)
	want := Coverage{Observed: total, ObservedRetry: retry, RetryLower: retry}
	checkCoverage(t, rows, true, true, want)

	rows[0].Attempt = Unknown
	want.ObservedRetry = nil
	checkCoverage(t, rows, true, true, want)

	// Complete timing establishes elapsed time independently of attribution.
	want.FullWindow = total
	checkCoverage(t, rows[:2], true, true, want)
	rows[0].Attempt = First
	want.ObservedRetry, want.FullWindowRetry = retry, retry
	checkCoverage(t, rows[:2], true, true, want)
}

func TestDisplayCoverageCompleteness(t *testing.T) {
	zero := new(big.Rat)
	rows := []Row{{"one", First, big.NewRat(1, 1)}, {"two", First, zero}}
	want := Coverage{Observed: big.NewRat(1, 1), ObservedRetry: zero, RetryLower: zero}
	for _, flags := range [][2]bool{{false, false}, {true, false}, {false, true}} {
		checkCoverage(t, rows, flags[0], flags[1], want)
		checkCoverage(t, nil, flags[0], flags[1], Coverage{})
	}
	want.FullWindow, want.FullWindowRetry = want.Observed, zero
	checkCoverage(t, rows, true, true, want)
	checkCoverage(t, nil, true, true, Coverage{zero, zero, zero, zero, zero})

	untimed := []Row{{"pending", First, nil}}
	checkCoverage(t, untimed, true, true, Coverage{})
	checkCoverage(t, untimed, false, false, Coverage{})
	checkCoverage(t, rows[1:], false, false, Coverage{
		Observed: zero, ObservedRetry: zero, RetryLower: zero,
	})
}

func TestDisplayCoverageInvalidRows(t *testing.T) {
	for _, rows := range [][]Row{
		{{ID: "duplicate"}, {ID: "duplicate"}},
		{{ID: "negative", Minutes: big.NewRat(-1, 1)}},
		{{ID: "invalid", Attempt: Witness(99)}},
		{{ID: ""}},
	} {
		got, err := DisplayCoverage(rows, false, false)
		if err == nil || got != nil {
			t.Errorf("invalid rows %v returned %v, %v", rows, got, err)
		}
	}
}

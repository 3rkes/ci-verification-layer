package retryreconcile

import (
	"math/big"
	"reflect"
	"testing"
)

func checkTotals(t *testing.T, rows []Row, measured, lower, exact string) *Result {
	t.Helper()
	got, err := Reconcile(rows)
	if err != nil {
		t.Fatal(err)
	}
	if got.Measured.RatString() != measured || got.RetryLower.RatString() != lower {
		t.Fatalf("measured %v, retry lower %v; want %s, %s", got.Measured, got.RetryLower, measured, lower)
	}
	if exact == "" {
		if got.ExactRetry != nil {
			t.Fatalf("expected unknown exact retry, got %v", got.ExactRetry)
		}
	} else if got.ExactRetry == nil || got.ExactRetry.RatString() != exact {
		t.Fatalf("exact retry %v, want %s", got.ExactRetry, exact)
	}
	return got
}

func TestRemoveFirstWitness(t *testing.T) {
	for _, minutes := range []*big.Rat{new(big.Rat), big.NewRat(5, 2)} {
		t.Run(minutes.RatString(), func(t *testing.T) {
			rows := []Row{{"job", First, minutes}}
			checkTotals(t, rows, minutes.RatString(), "0", "0")
			rows[0].Attempt = Unknown
			checkTotals(t, rows, minutes.RatString(), "0", "")
		})
	}
}

func TestVerifiedRetryLowerBound(t *testing.T) {
	rows := []Row{{"a", Retry, big.NewRat(1, 3)}, {"b", First, big.NewRat(1, 2)}}
	checkTotals(t, rows, "5/6", "1/3", "1/3")
	rows[1].Attempt = Unknown
	checkTotals(t, rows, "5/6", "1/3", "")
}

func TestUntimedIdentities(t *testing.T) {
	untimed := []Row{{"a", Retry, nil}, {"b", Unknown, nil}, {"c", First, nil}}
	rows := append([]Row{{"d", Retry, big.NewRat(1, 4)}}, untimed...)
	got := checkTotals(t, rows, "1/4", "1/4", "1/4")
	if !reflect.DeepEqual(got.Untimed, untimed) {
		t.Fatalf("untimed rows %v, want %v", got.Untimed, untimed)
	}
}

func TestRejectInvalidEvidence(t *testing.T) {
	first := Row{"a", First, big.NewRat(1, 1)}
	for name, bad := range map[string]Row{
		"duplicate": first,
		"conflicting attempt": {"a", Retry, first.Minutes},
		"conflicting measurement": {"a", First, big.NewRat(2, 1)},
		"conflicting timing presence": {"a", First, nil},
		"negative minutes": {"b", Retry, big.NewRat(-1, 2)},
		"invalid untimed witness": {"b", Witness(7), nil},
		"empty identity": {"", Unknown, nil},
		"padded identity": {" a", Retry, nil},
	} {
		t.Run(name, func(t *testing.T) {
			if got, err := Reconcile([]Row{first, bad}); err == nil || got != nil {
				t.Fatalf("expected rejection without partial totals, got %v, %v", got, err)
			}
		})
	}
}

func TestDuplicateRetryIdentityRedacted(t *testing.T) {
	const id = "sentinel/path/\"job\"\nprivate"
	first := Row{id, First, big.NewRat(61, 60)}
	for name, duplicate := range map[string]Row{
		"identical":   first,
		"conflicting": {id, Retry, first.Minutes},
		"untimed":     {id, First, nil},
	} {
		t.Run(name, func(t *testing.T) {
			rows := []Row{first, duplicate}
			const want = "row 1: repeated identity"
			if got, err := Reconcile(rows); got != nil || err == nil || err.Error() != want {
				t.Errorf("Reconcile: want nil result and %q, got %v, %v", want, got, err)
			}
			if got, err := DisplayCoverage(rows, false, true); got != nil || err == nil || err.Error() != want {
				t.Errorf("DisplayCoverage: want nil result and %q, got %v, %v", want, got, err)
			}
		})
	}

	rows := []Row{first, {"distinct", Retry, big.NewRat(2, 60)}}
	total, retry := big.NewRat(63, 60), big.NewRat(2, 60)
	checkTotals(t, rows, total.RatString(), retry.RatString(), retry.RatString())
	checkCoverage(t, rows, false, true, Coverage{Observed: total, ObservedRetry: retry, RetryLower: retry})
}

func TestInvalidUTF8IdentityRejectsSample(t *testing.T) {
	first := Row{"工程", First, big.NewRat(1, 2)}
	for name, bad := range map[string]Row{
		"measured": {"private\xff", Retry, big.NewRat(1, 3)},
		"untimed":  {"private\xe2\x82", Unknown, nil},
	} {
		t.Run(name, func(t *testing.T) {
			rows := []Row{first, bad}
			const want = "row 1: invalid identity"
			if got, err := Reconcile(rows); got != nil || err == nil || err.Error() != want {
				t.Errorf("Reconcile: expected nil result and %q", want)
			}
			if got, err := DisplayCoverage(rows, false, true); got != nil || err == nil || err.Error() != want {
				t.Errorf("DisplayCoverage: expected nil result and %q", want)
			}
		})
	}

	untimed := Row{"待機", Unknown, nil}
	rows := []Row{first, {"再試行\uFFFD", Retry, big.NewRat(1, 3)}, untimed}
	got := checkTotals(t, rows, "5/6", "1/3", "1/3")
	if !reflect.DeepEqual(got.Untimed, []Row{untimed}) {
		t.Error("expected the untimed Unicode identity to be preserved")
	}
}

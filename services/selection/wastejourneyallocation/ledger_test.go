package wastejourneyallocation

import (
	"slices"
	"strings"
	"testing"
)

type identity struct {
	scope, test string
	attempt     int
}
type observation struct {
	id                            identity
	seconds                       int
	unrelated, verifiedFlakyRetry bool
}
type contribution struct {
	seconds int
	reason  string
}
type totals struct{ observed, classified, unassigned, overlaps int }

// ledger describes only the selected scope's observed executions.
func ledger(scope string, rows []observation) map[identity]contribution {
	out := make(map[identity]contribution)
	for _, row := range rows {
		if row.id.scope != scope {
			continue
		}
		reason := "unknown"
		switch {
		case row.unrelated && row.verifiedFlakyRetry:
			reason = "unrelated+flaky-retry"
		case row.unrelated:
			reason = "unrelated"
		case row.verifiedFlakyRetry:
			reason = "flaky-retry"
		}
		out[row.id] = contribution{row.seconds, reason}
	}
	return out
}

// Reconcile each reported contribution against an independently supplied roster.
func reconcile(report, roster map[identity]contribution) (totals, string) {
	if len(report) != len(roster) {
		return totals{}, "coverage-mismatch"
	}
	var sum totals
	for id, want := range roster {
		got, found := report[id]
		if !found || got != want {
			return totals{}, "coverage-mismatch"
		}
		sum.observed += got.seconds
		if got.reason == "unknown" {
			sum.unassigned += got.seconds
		} else {
			sum.classified += got.seconds
		}
		if got.reason == "unrelated+flaky-retry" {
			sum.overlaps++
		}
	}
	return sum, "covered"
}

func TestStandaloneContributionLedger(t *testing.T) {
	const scope = "scope-private-A"
	const other = "scope-private-D"
	const path = "private-marker/spec/cart_test.go"
	a := identity{scope, path, 1}
	b := identity{scope, path, 2}
	c := identity{scope, "private-marker/spec/catalog_test.go", 1}
	d := identity{other, c.test, 1}
	rows := []observation{{a, 11, true, false}, {b, 5, true, true}, {c, 7, false, false}, {d, 7, true, false}}
	roster := map[identity]contribution{a: {11, "unrelated"}, b: {5, "unrelated+flaky-retry"}, c: {7, "unknown"}}
	checkReason := func(t *testing.T, reason string) {
		t.Helper()
		if !slices.Contains([]string{"unrelated", "unrelated+flaky-retry", "flaky-retry", "unknown", "covered", "coverage-mismatch"}, reason) {
			t.Fatal("unexpected reason")
		}
		for _, raw := range []string{scope, other, path, c.test, "private-marker"} {
			if strings.Contains(reason, raw) {
				t.Fatal("reason contains fixture identity")
			}
		}
	}
	t.Run("exact_identity_and_once_counted_union", func(t *testing.T) {
		report := ledger(scope, rows)
		for _, entry := range report {
			checkReason(t, entry.reason)
		}
		got, reason := reconcile(report, roster)
		checkReason(t, reason)
		if reason != "covered" || got != (totals{observed: 23, classified: 16, unassigned: 7, overlaps: 1}) {
			t.Fatalf("reconciliation: %+v (%s)", got, reason)
		}
	})
	t.Run("equal_duration_foreign_substitution", func(t *testing.T) {
		report := ledger(scope, rows)
		report[d] = report[c]
		delete(report, c)
		got, reason := reconcile(report, roster)
		checkReason(t, reason)
		if reason != "coverage-mismatch" || got != (totals{}) {
			t.Fatal("foreign identity accepted as coverage")
		}
	})
}

package packageskips

import (
	"reflect"
	"testing"
)

func TestPackageSkips(t *testing.T) {
	empty := event{Package: "p0", Action: "skip"}
	pass := event{Package: "p1", Action: "pass"}
	first := event{Package: "p1", Test: "t0", Action: "pass"}
	second := event{Package: "p1", Test: "t1", Action: "pass"}
	failure := event{Package: "p1", Test: "t1", Action: "fail"}
	noise := event{Package: "p1", Test: "t1", Action: "output", Output: "FAIL private-marker SKIP PASS"}
	mixed := totals{passed: 1, skipped: 1}
	for _, tc := range []struct {
		name   string
		events []event
		exit   int
		want   report
	}{
		{"empty_package", []event{empty, first, noise, second, pass}, 0,
			report{packages: mixed, cases: totals{passed: 2}, complete: true}},
		{"named_skip", []event{empty, first, {Package: "p1", Test: "t1", Action: "skip"}, pass}, 0,
			report{packages: mixed, cases: mixed, complete: true}},
		{"populated_skip", []event{empty, noise, {Package: "p1", Action: "skip"}}, 0,
			report{packages: totals{skipped: 2}, cases: totals{unobserved: 2}}},
		{"missing_terminal", []event{empty, first, second, noise}, 0,
			report{packages: totals{skipped: 1, unobserved: 1}, cases: totals{passed: 2}}},
		{"failed_sibling", []event{empty, first, failure, {Package: "p1", Action: "fail"}}, 7,
			report{packages: totals{skipped: 1, failed: 1}, cases: totals{passed: 1, failed: 1}, failures: []key{{"p1", ""}, {"p1", "t1"}}, exit: 7, complete: true}},
		{"failure_with_gap", []event{empty, first, failure, noise}, 9,
			report{packages: totals{skipped: 1, unobserved: 1}, cases: totals{passed: 1, failed: 1}, failures: []key{{"p1", "t1"}}, exit: 9}},
		{"unknown_alias", []event{empty, first, second, pass, {Package: "private-marker", Action: "fail"}}, 3,
			report{packages: mixed, cases: totals{passed: 2}, unmatchedFailures: 1, exit: 3}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := observe(tc.events, tc.exit)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
			t.Logf("%+v", got)
		})
	}
}

package blockers

import (
	"reflect"
	"testing"
)

func TestSharedBuildBlocker(t *testing.T) {
	a, b, c := Leaf{"p1", "t1"}, Leaf{"p2", "t2"}, Leaf{"p3", "t3"}
	inventory := []Leaf{a, b, c}
	first := Event{Package: "p1", Action: "fail", FailedBuild: "d1"}
	second := Event{Package: "p2", Action: "fail", FailedBuild: "d1"}
	both := []string{"p1", "p2"}
	shared := map[string][]string{"d1": both}
	for _, tc := range []struct {
		name   string
		exit   int
		events []Event
		want   Result
	}{
		{"shared", 17, []Event{first, second},
			Result{Exit: 17, FailedPackages: both, BlockedBy: shared, Unobserved: inventory}},
		{"distinct", 2, []Event{first, {Package: "p2", Action: "fail", FailedBuild: "d2"}},
			Result{Exit: 2, FailedPackages: both, BlockedBy: map[string][]string{"d1": {"p1"}, "d2": {"p2"}}, Unobserved: inventory}},
		{"unknown", 3, []Event{first, {Package: "p2", Action: "fail"}},
			Result{Exit: 3, FailedPackages: both, BlockedBy: map[string][]string{"d1": {"p1"}}, UnknownBuild: []string{"p2"}, Unobserved: inventory}},
		{"sibling", 5, []Event{first, second, {Package: "p3", Test: "t3", Action: "fail"}, {Package: "p3", Action: "fail"}},
			Result{Exit: 5, FailedPackages: []string{"p1", "p2", "p3"}, BlockedBy: shared, UnknownBuild: []string{"p3"}, FailedTests: []Leaf{c}, Unobserved: []Leaf{a, b}}},
		{"green", 0, []Event{{Package: "p1", Test: "t1", Action: "pass"}, {Package: "p2", Test: "t2", Action: "pass"}, {Package: "p3", Test: "t3", Action: "pass"}},
			Result{BlockedBy: map[string][]string{}}},
		{"output only", 9, []Event{{Package: "p1", Test: "t1", Action: "output", Output: "FAIL t1"}, {Package: "p2", Action: "output", Output: "d1 build failed"}},
			Result{Exit: 9, BlockedBy: map[string][]string{}, Unobserved: inventory}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Observe(tc.exit, inventory, tc.events)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %#v, want %#v", got, tc.want)
			}
		})
	}
}

package contract

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"
)

type coverageDelivery struct {
	repo, head, runner, run, attempt, test string
	ordinal                                int
	paths                                  []string
}

func measurement(test string, ordinal int, paths []string) coverageDelivery {
	return coverageDelivery{"example/widgets", "1111111111111111111111111111111111111111", "pytest", "run-11", "attempt-1", test, ordinal, paths}
}

type coverageTrace struct {
	events []event
	exit   int
}

// Only enrich native rows. A disagreement invalidates just that measurement.
func joinCoverage(native coverageTrace, deliveries []coverageDelivery) coverageTrace {
	native.events = slices.Clone(native.events)
	for i, e := range native.events {
		var paths []string
		for _, d := range deliveries {
			if d.repo != e.Repo || d.head != e.Head || d.runner != e.Runner ||
				d.run != e.Run || d.attempt != e.Attempt || d.test != e.ID || d.ordinal != e.N {
				continue
			}
			if paths != nil && !slices.Equal(paths, d.paths) {
				paths = nil
				break
			}
			paths = d.paths
		}
		if paths != nil {
			paths = slices.Clone(paths)
			native.events[i].Coverage = &paths
		}
	}
	return native
}

func checkCoverageTrace(t *testing.T, deliveries []coverageDelivery, retry []string) {
	t.Helper()
	got := joinCoverage(coverageTrace{rows(), 1}, deliveries)
	want := rows()
	want[0].Coverage = &[]string{"src/selected.py"}
	want[1].Coverage = &[]string{}
	if retry != nil {
		want[2].Coverage = &retry
	}
	if got.exit != 1 || !reflect.DeepEqual(got.events, want) {
		actual, _ := json.Marshal(got.events)
		expected, _ := json.Marshal(want)
		t.Fatalf("exit %d, rows %s; want exit 1, rows %s", got.exit, actual, expected)
	}
	check(t, reconcile(trust(t), job(), collected(), got.events), true, key{b, 2})
}

func siblingMeasurements() []coverageDelivery {
	return []coverageDelivery{measurement(b, 1, []string{}), measurement(a, 1, []string{"src/selected.py"})}
}

func TestCoverageStaysWithExactAttempt(t *testing.T) {
	retry := measurement(b, 2, []string{"src/retry.py", "src/shared.py"})
	deliveries := append([]coverageDelivery{retry}, siblingMeasurements()...)
	checkCoverageTrace(t, deliveries, []string{"src/retry.py", "src/shared.py"})
}

func TestForeignCoverageCannotFillMissingAttempt(t *testing.T) {
	for name, change := range map[string]func(*coverageDelivery){
		"repo":    func(d *coverageDelivery) { d.repo = "example/other" },
		"head":    func(d *coverageDelivery) { d.head = "2222222222222222222222222222222222222222" },
		"runner":  func(d *coverageDelivery) { d.runner = "jest" },
		"run":     func(d *coverageDelivery) { d.run = "run-12" },
		"attempt": func(d *coverageDelivery) { d.attempt = "attempt-2" },
		"test":    func(d *coverageDelivery) { d.test = a },
		"ordinal": func(d *coverageDelivery) { d.ordinal = 3 },
	} {
		t.Run(name, func(t *testing.T) {
			stale := measurement(b, 2, []string{"src/stale.py"})
			change(&stale)
			checkCoverageTrace(t, append(siblingMeasurements(), stale), nil)
		})
	}
}

func TestConflictingCoverageRemainsUnavailable(t *testing.T) {
	first := measurement(b, 2, []string{"src/first.py"})
	second := measurement(b, 2, []string{"src/second.py"})
	checkCoverageTrace(t, append(siblingMeasurements(), first, second), nil)
	checkCoverageTrace(t, append(siblingMeasurements(), second, first), nil)
}

func TestCoverageSnapshotSurvivesBufferReuse(t *testing.T) {
	selected := []string{"src/selected.py"}
	retry := []string{"src/retry.py", "src/shared.py"}
	native := coverageTrace{rows(), 1}
	got := joinCoverage(native, []coverageDelivery{
		measurement(a, 1, selected),
		measurement(b, 1, []string{}),
		measurement(b, 2, retry),
	})

	want := rows()
	want[0].Coverage = &[]string{"src/selected.py"}
	want[1].Coverage = &[]string{}
	want[2].Coverage = &[]string{"src/retry.py", "src/shared.py"}
	expected, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}

	selected[0] = "src/next.py"
	retry[0], retry[1] = "src/other.py", "src/later.py"
	actual, err := json.Marshal(got.events)
	if err != nil {
		t.Fatal(err)
	}
	if got.exit != 1 || string(actual) != string(expected) {
		t.Fatalf("exit %d, rows %s; want exit 1, rows %s", got.exit, actual, expected)
	}
	check(t, reconcile(trust(t), job(), collected(), got.events), true, key{b, 2})

	(*got.events[0].Coverage)[0] = "src/edited.py"
	if selected[0] != "src/next.py" || !reflect.DeepEqual(native.events, rows()) ||
		!reflect.DeepEqual(got.events[1:], want[1:]) {
		t.Fatal("editing selected coverage changed the producer buffer, native rows or sibling attempts")
	}
}

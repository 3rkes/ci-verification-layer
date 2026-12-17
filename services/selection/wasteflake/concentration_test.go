package wasteflake_test

import (
	"fmt"
	"maps"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"

	wf "github.com/3rkes/ci-verification-layer/services/selection/wasteflake"
)

var scope = wf.JobScope{Repo: "private-repo", HeadSHA: "private-head", RunID: "private-run", RunAttemptID: "private-attempt", JobID: "private-job"}

func duration(n int64) *int64 { return &n }

func event(id string, attempt int, ms int64) wf.Observation {
	return wf.Observation{Key: wf.Key{Repo: scope.Repo, HeadSHA: scope.HeadSHA, RunID: scope.RunID, RunAttemptID: scope.RunAttemptID, Runner: "private-runner", TestID: id, TestAttempt: attempt}, DurationMS: duration(ms), Coverage: []string{"private-path"}}
}

func batches(rows ...wf.Observation) (wf.JobEvents, wf.JobClassifications) {
	labels := make(map[wf.Key]string)
	for _, row := range rows {
		labels[row.Key] = "flaky"
	}
	return wf.JobEvents{Scope: scope, Events: rows}, wf.JobClassifications{Scope: scope, Labels: labels}
}

func check(t *testing.T, events wf.JobEvents, labels wf.JobClassifications, want wf.FlakyConcentration) {
	t.Helper()
	before := slices.Clone(events.Events)
	for i, row := range before {
		if row.DurationMS != nil {
			before[i].DurationMS = duration(*row.DurationMS)
		}
		before[i].Coverage = slices.Clone(row.Coverage)
	}
	original := maps.Clone(labels.Labels)
	for _, reverse := range []bool{false, true} {
		if reverse {
			events.Events = slices.Clone(events.Events)
			slices.Reverse(events.Events)
			slices.Reverse(before)
		}
		got, err := wf.SummarizeFlakyConcentration(scope, events, labels)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("reverse=%t: got %+v, %v; want %+v", reverse, got, err, want)
		}
		if strings.Contains(fmt.Sprintf("%#v", got), "private-") {
			t.Fatal("identifier in summary")
		}
		if !reflect.DeepEqual(before, events.Events) || !maps.Equal(original, labels.Labels) {
			t.Fatal("caller input changed")
		}
	}
}

func TestFlakyConcentrationAttemptsAndTies(t *testing.T) {
	a := event("private-A", 1, 7)
	other := event("private-A", 1, 2)
	other.Runner = "private-other"
	for _, b := range []int64{10, 11} {
		events, labels := batches(a, event("private-A", 2, 3), a, event("private-B", 1, b), other)
		ties := 2
		if b == 11 {
			ties = 1
		}
		check(t, events, labels, wf.FlakyConcentration{MeasuredGroups: 3, MaximumMS: duration(b), MaximumStatus: wf.SubtotalMeasured, GroupsAtMaximum: ties, KnownFlakyMS: duration(12 + b), TotalStatus: wf.SubtotalMeasured})
	}
}

func TestFlakyConcentrationPartialEvidence(t *testing.T) {
	untimed := event("A", 2, 0)
	untimed.DurationMS = nil
	clean := event("clean", 1, 90)
	unknown := event("unknown", 1, 70)
	events, labels := batches(event("A", 1, 4), untimed, event("negative", 1, -3), event("", 1, 30), event("conflict", 1, 5), event("conflict", 1, 6), clean, unknown)
	labels.Labels[clean.Key] = "non_flaky"
	delete(labels.Labels, unknown.Key)
	check(t, events, labels, wf.FlakyConcentration{MeasuredGroups: 1, MaximumMS: duration(4), MaximumStatus: wf.SubtotalMeasured, GroupsAtMaximum: 1, KnownFlakyMS: duration(4), TotalStatus: wf.SubtotalMeasured, Incomplete: true})
}

func TestFlakyConcentrationMeasuredZero(t *testing.T) {
	events, labels := batches()
	check(t, events, labels, wf.FlakyConcentration{MaximumStatus: wf.SubtotalUnavailable, TotalStatus: wf.SubtotalUnavailable, Incomplete: true})
	events, labels = batches(event("A", 1, 0), event("B", 1, 0))
	check(t, events, labels, wf.FlakyConcentration{MeasuredGroups: 2, MaximumMS: duration(0), MaximumStatus: wf.SubtotalMeasured, GroupsAtMaximum: 2, KnownFlakyMS: duration(0), TotalStatus: wf.SubtotalMeasured})
}

func TestFlakyConcentrationIndependentOverflow(t *testing.T) {
	max := event("A", 1, math.MaxInt64)
	events, labels := batches(max, event("B", 1, 1))
	check(t, events, labels, wf.FlakyConcentration{MeasuredGroups: 2, MaximumMS: duration(math.MaxInt64), MaximumStatus: wf.SubtotalMeasured, GroupsAtMaximum: 1, TotalStatus: wf.SubtotalOverflow, Incomplete: true})
	events, labels = batches(max, event("A", 2, 1), event("B", 1, 0))
	check(t, events, labels, wf.FlakyConcentration{MeasuredGroups: 2, MaximumStatus: wf.SubtotalOverflow, TotalStatus: wf.SubtotalOverflow, Incomplete: true})
}

func TestFlakyConcentrationAtomicScopeErrors(t *testing.T) {
	for _, foreign := range []bool{true, false} {
		row := event("private-A", 1, 8)
		events, labels := batches(row)
		if foreign {
			key := row.Key
			key.Repo = "private-foreign"
			labels.Labels[key] = "flaky"
		} else {
			events.Scope.JobID = "private-other"
		}
		got, err := wf.SummarizeFlakyConcentration(scope, events, labels)
		if err == nil || got != (wf.FlakyConcentration{}) || strings.Contains(err.Error(), "private-") {
			t.Fatalf("expected atomic identifier-free error, got %+v, %v", got, err)
		}
	}
}

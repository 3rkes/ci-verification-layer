package wasteflake_test

import (
	"encoding/json"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"

	wf "github.com/3rkes/ci-verification-layer/services/selection/wasteflake"
)

func resultTimeDuration(ms int64) *int64 { return &ms }

func occurrence(attempt int, result string, ms *int64) wf.Observation {
	return wf.Observation{
		Key:    wf.Key{Repo: "private-repo", HeadSHA: "private-head", Runner: "private-runner", RunID: "private-run", RunAttemptID: "private-attempt", TestID: "private-test", TestAttempt: attempt},
		Result: result, DurationMS: ms, Coverage: []string{"private-path"}, ObservedAt: "private-time",
	}
}

func resultTimeBatches(rows ...wf.Observation) (wf.JobEvents, wf.JobClassifications) {
	scope := wf.JobScope{Repo: "private-repo", HeadSHA: "private-head", RunID: "private-run", RunAttemptID: "private-attempt", JobID: "private-job"}
	labels := make(map[wf.Key]string)
	for _, row := range rows {
		labels[row.Key] = "flaky"
	}
	return wf.JobEvents{Scope: scope, Events: rows}, wf.JobClassifications{Scope: scope, Labels: labels}
}

func measured(count int, ms int64) wf.FlakyResultTime {
	return wf.FlakyResultTime{Count: count, KnownFlakyMS: resultTimeDuration(ms), Status: wf.SubtotalMeasured}
}

var emptyTime = wf.FlakyResultTime{Status: wf.SubtotalUnavailable}

func checkSummary(t *testing.T, events wf.JobEvents, labels wf.JobClassifications, want wf.FlakyResultSummary) {
	t.Helper()
	before := slices.Clone(events.Events)
	for i, row := range before {
		before[i].Coverage = slices.Clone(row.Coverage)
		if row.DurationMS != nil {
			before[i].DurationMS = resultTimeDuration(*row.DurationMS)
		}
	}
	saved := make(map[wf.Key]string)
	for k, v := range labels.Labels {
		saved[k] = v
	}
	got, err := wf.SummarizeFlakyResults(events.Scope, events, labels)
	data, marshalErr := json.Marshal(got)
	if err != nil || marshalErr != nil || strings.Contains(string(data), "private-") || !reflect.DeepEqual(got, want) {
		expected, _ := json.Marshal(want)
		t.Fatalf("got %s (%v, %v), want %s", data, err, marshalErr, expected)
	}
	if !reflect.DeepEqual(events.Events, before) || !reflect.DeepEqual(saved, labels.Labels) {
		t.Fatal("caller input changed")
	}
}

func TestFlakyResultsPartition(t *testing.T) {
	failure := occurrence(1, "failed", resultTimeDuration(8))
	pass := occurrence(2, "passed", resultTimeDuration(5))
	clean := occurrence(4, "failed", resultTimeDuration(20))
	unknown := occurrence(5, "passed", resultTimeDuration(30))
	events, labels := resultTimeBatches(failure, failure, pass, occurrence(3, "FAILED", resultTimeDuration(2)), clean, unknown)
	labels.Labels[clean.Key] = "non_flaky"
	delete(labels.Labels, unknown.Key)
	want := wf.FlakyResultSummary{Failed: measured(1, 8), Passed: measured(1, 5), Other: measured(1, 2), Overall: measured(3, 15), Incomplete: true}
	checkSummary(t, events, labels, want)
	slices.Reverse(events.Events)
	checkSummary(t, events, labels, want)
}

func TestFlakyResultsLonePass(t *testing.T) {
	events, labels := resultTimeBatches(occurrence(1, "passed", resultTimeDuration(5)))
	checkSummary(t, events, labels, wf.FlakyResultSummary{Failed: emptyTime, Passed: measured(1, 5), Other: emptyTime, Overall: measured(1, 5)})
}

func TestFlakyResultsConflict(t *testing.T) {
	a := occurrence(1, "failed", resultTimeDuration(9))
	b := a
	b.Result = "passed"
	events, labels := resultTimeBatches(a, a, occurrence(2, "private-other", resultTimeDuration(3)), b)
	want := wf.FlakyResultSummary{Failed: emptyTime, Passed: emptyTime, Other: measured(1, 3), Overall: measured(1, 3), Incomplete: true}
	checkSummary(t, events, labels, want)
	slices.Reverse(events.Events)
	checkSummary(t, events, labels, want)
}

func TestFlakyResultsUntimedAndZero(t *testing.T) {
	events, labels := resultTimeBatches(occurrence(1, "failed", nil), occurrence(2, "failed", resultTimeDuration(-1)))
	untimed := wf.FlakyResultTime{Count: 2, Untimed: 2, Status: wf.SubtotalUnavailable}
	want := wf.FlakyResultSummary{Failed: untimed, Passed: emptyTime, Other: emptyTime, Overall: untimed, Incomplete: true}
	checkSummary(t, events, labels, want)
	zero := occurrence(3, "passed", resultTimeDuration(0))
	events.Events = append(events.Events, zero)
	labels.Labels[zero.Key] = "flaky"
	want.Passed = measured(1, 0)
	want.Overall = measured(3, 0)
	want.Overall.Untimed = 2
	checkSummary(t, events, labels, want)
}

func TestFlakyResultsOverflow(t *testing.T) {
	events, labels := resultTimeBatches(occurrence(1, "failed", resultTimeDuration(math.MaxInt64)), occurrence(2, "passed", resultTimeDuration(1)))
	overflow := wf.FlakyResultTime{Count: 2, Status: wf.SubtotalOverflow}
	want := wf.FlakyResultSummary{Failed: measured(1, math.MaxInt64), Passed: measured(1, 1), Other: emptyTime, Overall: overflow, Incomplete: true}
	checkSummary(t, events, labels, want)
	extra := occurrence(3, "failed", resultTimeDuration(1))
	events.Events = append(events.Events, extra)
	labels.Labels[extra.Key] = "flaky"
	want.Failed = overflow
	want.Overall.Count++
	checkSummary(t, events, labels, want)
	slices.Reverse(events.Events)
	checkSummary(t, events, labels, want)
}

func TestFlakyResultsRejectForeignEvidence(t *testing.T) {
	events, labels := resultTimeBatches(occurrence(1, "passed", resultTimeDuration(3)))
	reject := func() {
		t.Helper()
		got, err := wf.SummarizeFlakyResults(events.Scope, events, labels)
		if err == nil || strings.Contains(err.Error(), "private-") || got != (wf.FlakyResultSummary{}) {
			t.Fatalf("expected empty summary and anonymous error, got %+v, %v", got, err)
		}
	}
	foreign := occurrence(2, "failed", resultTimeDuration(7))
	foreign.Repo = "private-foreign"
	events.Events = append(events.Events, foreign)
	reject()
	events.Events = events.Events[:1]
	labels.Scope.JobID = "private-wrong"
	reject()
	labels.Scope = events.Scope
	labels.Labels[foreign.Key] = "flaky"
	reject()
}

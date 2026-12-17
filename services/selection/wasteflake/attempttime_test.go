package wasteflake

import (
	"fmt"
	"maps"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
)

var attemptScope = JobScope{"private-repo", "private-sha", "private-run", "private-attempt", "private-job"}

func attemptMS(n int64) *int64 { return &n }

func attemptEvent(id string, attempt int, ms *int64) Observation {
	s := attemptScope
	return Observation{
		Key:        Key{Repo: s.Repo, HeadSHA: s.HeadSHA, RunID: s.RunID, RunAttemptID: s.RunAttemptID, Runner: "private-runner", TestID: id, TestAttempt: attempt},
		DurationMS: ms, Coverage: []string{"private-path"},
	}
}

func checkAttemptTimes(t *testing.T, rows []Observation, labels map[Key]string, want FlakyAttemptTimes) Report {
	t.Helper()
	s := attemptScope
	var report Report
	for range 2 {
		events := JobEvents{s, rows}
		classes := JobClassifications{s, labels}
		saved := make([]Observation, len(rows))
		for i, row := range rows {
			saved[i] = snapshotObservation(row)
		}
		prior := maps.Clone(labels)
		baseline, err := AttributeJob(s, events, classes)
		if err != nil {
			t.Fatal("fixture failed scope validation")
		}
		got, times, err := AttributeJobAttempts(s, events, classes)
		if err != nil || !reflect.DeepEqual(got, baseline) {
			t.Fatal("report differs from AttributeJob")
		}
		if !reflect.DeepEqual(times, want) {
			t.Fatalf("unexpected attempt totals: %+v, want %+v", times, want)
		}
		if strings.Contains(fmt.Sprintf("%+v", times), "private-") {
			t.Fatal("identifier leaked in breakdown")
		}
		if !reflect.DeepEqual(saved, rows) || !maps.Equal(prior, labels) {
			t.Fatal("caller inputs changed")
		}
		report = got
		rows = slices.Clone(rows)
		slices.Reverse(rows) // Labels stay paired by full occurrence key.
	}
	return report
}

func TestAttemptTimeRedeliveryAndGaps(t *testing.T) {
	a := attemptEvent("private-test", 1, attemptMS(7))
	b := attemptEvent("private-test", 2, attemptMS(20))
	c := attemptEvent("private-test", 4, attemptMS(3))
	labels := ResolveClassifications([]Classification{{a.Key, "flaky"}, {b.Key, "non_flaky"}, {c.Key, "flaky"}})
	r := checkAttemptTimes(t, []Observation{a, a, b, c}, labels, FlakyAttemptTimes{
		First: AttemptTime{1, 0, SubtotalMeasured, attemptMS(7)},
		Later: AttemptTime{1, 0, SubtotalMeasured, attemptMS(3)},
	})
	if r.KnownFlakyMS == nil || *r.KnownFlakyMS != 10 || r.Entries[a.Key].Redeliveries != 1 {
		t.Fatal("expected 10 ms and one redelivery")
	}
}

func TestAttemptTimeLoneThird(t *testing.T) {
	a := attemptEvent("private-test", 3, attemptMS(6))
	checkAttemptTimes(t, []Observation{a}, map[Key]string{a.Key: "flaky"}, FlakyAttemptTimes{
		First: AttemptTime{Status: SubtotalUnavailable},
		Later: AttemptTime{1, 0, SubtotalMeasured, attemptMS(6)},
	})
}

func TestAttemptTimeUntimedAndZero(t *testing.T) {
	a := attemptEvent("private-a", 1, nil)
	b := attemptEvent("private-b", 1, attemptMS(-1))
	c := attemptEvent("private-a", 2, attemptMS(0))
	checkAttemptTimes(t, []Observation{a, b, c}, map[Key]string{a.Key: "flaky", b.Key: "flaky", c.Key: "flaky"}, FlakyAttemptTimes{
		First: AttemptTime{2, 2, SubtotalUnavailable, nil},
		Later: AttemptTime{1, 0, SubtotalMeasured, attemptMS(0)},
	})
}

func TestAttemptTimeExclusions(t *testing.T) {
	a := attemptEvent("private-test", 1, attemptMS(7))
	conflict := attemptEvent("private-test", 1, attemptMS(8))
	missing := attemptEvent("", 2, attemptMS(2))
	unknown := attemptEvent("private-test", 3, attemptMS(4))
	unused := attemptEvent("private-test", 4, nil)
	absent := attemptEvent("private-test", 5, attemptMS(6))
	checkAttemptTimes(t, []Observation{a, conflict, missing, unknown, absent}, map[Key]string{
		a.Key: "flaky", missing.Key: "flaky", unknown.Key: "unknown", unused.Key: "flaky",
	}, FlakyAttemptTimes{First: AttemptTime{Status: SubtotalUnavailable}, Later: AttemptTime{Status: SubtotalUnavailable}})
}

func TestAttemptTimeIndependentOverflow(t *testing.T) {
	a := attemptEvent("private-a", 1, attemptMS(math.MaxInt64))
	b := attemptEvent("private-a", 2, attemptMS(1))
	labels := map[Key]string{a.Key: "flaky", b.Key: "flaky"}
	want := FlakyAttemptTimes{
		First: AttemptTime{1, 0, SubtotalMeasured, attemptMS(math.MaxInt64)},
		Later: AttemptTime{1, 0, SubtotalMeasured, attemptMS(1)},
	}
	r := checkAttemptTimes(t, []Observation{a, b}, labels, want)
	if r.KnownFlakyMS != nil || !r.Incomplete {
		t.Fatal("expected global overflow")
	}
	c := attemptEvent("private-b", 1, attemptMS(1))
	d := attemptEvent("private-c", 1, nil)
	labels[c.Key], labels[d.Key] = "flaky", "flaky"
	want.First = AttemptTime{3, 1, SubtotalOverflow, nil}
	checkAttemptTimes(t, []Observation{a, b, c, d}, labels, want)
}

func TestAttemptTimeAtomicScopeFailure(t *testing.T) {
	s := attemptScope
	a := attemptEvent("private-test", 1, attemptMS(7))
	foreign := s
	foreign.JobID = "private-other"
	unused := a.Key
	unused.RunID = "private-other"
	for _, labels := range []JobClassifications{
		{foreign, map[Key]string{a.Key: "flaky"}},
		{s, map[Key]string{a.Key: "flaky", unused: "flaky"}},
	} {
		report, times, err := AttributeJobAttempts(s, JobEvents{s, []Observation{a}}, labels)
		if err == nil || strings.Contains(err.Error(), "private-") || !reflect.DeepEqual(report, Report{}) || times != (FlakyAttemptTimes{}) {
			t.Fatal("expected sanitized error without partial results")
		}
	}
}

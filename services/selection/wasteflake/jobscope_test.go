package wasteflake

import (
	"math"
	"reflect"
	"testing"
)

func TestAttributeJob(t *testing.T) {
	a := JobScope{Repo: "demo/repo", HeadSHA: "abc", RunID: "run", RunAttemptID: "1", JobID: "A"}
	b := a
	b.JobID = "B"
	k := Key{Repo: a.Repo, HeadSHA: a.HeadSHA, RunID: a.RunID, RunAttemptID: a.RunAttemptID, Runner: "go", TestID: "TestExample", TestAttempt: 1}
	ms := int64(7)
	event := Observation{Key: k, Result: "failed", DurationMS: &ms}
	events := JobEvents{a, []Observation{event}}
	labels := JobClassifications{a, map[Key]string{k: "flaky"}}
	reject := func(t *testing.T, expected JobScope, e JobEvents, l JobClassifications) {
		t.Helper()
		report, quality, failure := AttributeJobWithQuality(expected, e, l)
		if failure == nil || !reflect.DeepEqual(report, Report{}) || quality != (JobQuality{}) {
			t.Fatalf("expected rejection without partial data, got %+v, %+v, %v", report, quality, failure)
		}
		got, err := AttributeJob(expected, e, l)
		if err == nil || err.Error() != failure.Error() {
			t.Fatalf("different rejection: %v vs %v", err, failure)
		}
		if err == nil || !reflect.DeepEqual(got, Report{}) {
			t.Fatalf("want error and empty report, got %+v, %v", got, err)
		}
	}
	t.Run("MatchedA", func(t *testing.T) {
		got, err := AttributeJob(a, events, labels)
		if err != nil || got.KnownFlakyMS == nil || *got.KnownFlakyMS != 7 || got.Incomplete {
			t.Fatalf("want 7 ms, got %+v, %v", got, err)
		}
	})
	t.Run("IdenticalKeyBLabels", func(t *testing.T) {
		reject(t, a, events, JobClassifications{b, map[Key]string{k: "flaky"}})
	})
	for _, tc := range []struct {
		name     string
		field    func(*JobScope) *string
		keyField func(*Key) *string
	}{
		{"Repo", func(s *JobScope) *string { return &s.Repo }, func(k *Key) *string { return &k.Repo }},
		{"HeadSHA", func(s *JobScope) *string { return &s.HeadSHA }, func(k *Key) *string { return &k.HeadSHA }},
		{"RunID", func(s *JobScope) *string { return &s.RunID }, func(k *Key) *string { return &k.RunID }},
		{"RunAttemptID", func(s *JobScope) *string { return &s.RunAttemptID }, func(k *Key) *string { return &k.RunAttemptID }},
		{"JobID", func(s *JobScope) *string { return &s.JobID }, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			missing := a
			*tc.field(&missing) = ""
			reject(t, missing, JobEvents{missing, events.Events}, JobClassifications{missing, labels.Labels})
			other := a
			*tc.field(&other) = "other"
			reject(t, other, events, labels)
			for _, tag := range []JobScope{missing, other} {
				reject(t, a, JobEvents{tag, events.Events}, labels)
				reject(t, a, events, JobClassifications{tag, labels.Labels})
			}
			if tc.keyField != nil {
				foreign := event
				*tc.keyField(&foreign.Key) = "other"
				reject(t, a, JobEvents{a, []Observation{event, foreign}}, labels)
				reject(t, a, events, JobClassifications{a, map[Key]string{k: "flaky", foreign.Key: "flaky"}})
			}
		})
	}
}

func TestAttributeJobWithQuality(t *testing.T) {
	scope := JobScope{Repo: "demo/repo", HeadSHA: "abc", RunID: "run", RunAttemptID: "1", JobID: "A"}
	key := func(id string) Key {
		return Key{Repo: scope.Repo, HeadSHA: scope.HeadSHA, RunID: scope.RunID, RunAttemptID: scope.RunAttemptID, Runner: "go", TestID: id, TestAttempt: 1}
	}
	a, b, c, spare := key("A"), key("B"), key("C"), key("spare")
	event := func(k Key, ms int64) Observation {
		return Observation{Key: k, Result: "failed", DurationMS: &ms, Coverage: []string{"file.go"}}
	}
	check := func(t *testing.T, rows []Observation, labels map[Key]string, want JobQuality) Report {
		t.Helper()
		e, l := JobEvents{scope, rows}, JobClassifications{scope, labels}
		r, q, err := AttributeJobWithQuality(scope, e, l)
		if err != nil || q != want {
			t.Fatalf("quality %+v, want %+v, error %v", q, want, err)
		}
		legacy, err := AttributeJob(scope, e, l)
		if err != nil || !reflect.DeepEqual(legacy, r) || !reflect.DeepEqual(r, Attribute(rows, labels)) {
			t.Fatalf("job attribution changed: %+v, %+v, %v", r, legacy, err)
		}
		return r
	}
	t.Run("MeasuredZeroConflictReorderingAndMutation", func(t *testing.T) {
		zero, first, second := event(a, 0), event(b, 1), event(b, 2)
		second.Result = "passed"
		rows := []Observation{zero, zero, first, second, event(c, 3)}
		labels := map[Key]string{a: "flaky", b: "flaky", spare: "non_flaky"}
		want := JobQuality{Subtotal: SubtotalMeasured, Join: LabelJoin{Matched: 2, ObservationOnly: 1, LabelOnly: 1},
			Conflicts: ConflictCounts{ConflictingKeys: 1, Result: 1, DurationMS: 1}, NeedsReview: true}
		r := check(t, rows, labels, want)
		reversed := check(t, []Observation{rows[4], second, first, zero, zero}, labels, want)
		*zero.DurationMS = 42
		zero.Coverage[0] = "changed"
		rows[0].Result = "passed"
		delete(labels, a)
		for _, report := range []Report{r, reversed} {
			if !report.Incomplete || report.KnownFlakyMS == nil || *report.KnownFlakyMS != 0 || report.Entries[a].Redeliveries != 1 {
				t.Fatalf("lost repeated measured zero: %+v", report)
			}
			if !reflect.DeepEqual(report.Entries[a].Observations, []Observation{event(a, 0)}) {
				t.Fatal("ledger retained mutable input")
			}
		}
	})
	t.Run("SpareLabelOnly", func(t *testing.T) {
		rows := []Observation{event(a, 7)}
		labels := map[Key]string{a: "flaky"}
		want := JobQuality{Subtotal: SubtotalMeasured, Join: LabelJoin{Matched: 1}}
		clean := check(t, rows, labels, want)
		labels[spare] = "flaky"
		want.Join.LabelOnly = 1
		want.NeedsReview = true
		withSpare := check(t, rows, labels, want)
		if clean.Incomplete || !reflect.DeepEqual(clean, withSpare) {
			t.Fatal("unused label changed complete ledger")
		}
	})
	t.Run("Unavailable", func(t *testing.T) {
		r := check(t, []Observation{event(a, 1)}, map[Key]string{a: "non_flaky"}, JobQuality{Subtotal: SubtotalUnavailable, Join: LabelJoin{Matched: 1}})
		if r.KnownFlakyMS != nil || r.Incomplete {
			t.Fatalf("unexpected ledger %+v", r)
		}
	})
	t.Run("Overflow", func(t *testing.T) {
		r := check(t, []Observation{event(a, math.MaxInt64), event(b, 1)}, map[Key]string{a: "flaky", b: "flaky"},
			JobQuality{Subtotal: SubtotalOverflow, Join: LabelJoin{Matched: 2}, NeedsReview: true})
		if r.KnownFlakyMS != nil || !r.Incomplete {
			t.Fatalf("unexpected ledger %+v", r)
		}
	})
}

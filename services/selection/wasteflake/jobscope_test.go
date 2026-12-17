package wasteflake

import (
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
		got, err := AttributeJob(expected, e, l)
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

package wasteflake

import (
	"maps"
	"reflect"
	"slices"
	"testing"
)

func labelJoinEvent() Observation {
	ms := int64(8)
	return Observation{
		Key:    Key{"example/widgets", "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "pytest", "run-11", "attempt-1", "test_login", 1},
		Result: "failed", DurationMS: &ms,
	}
}

func TestReconcileLabelsCompleteWithAbsentRetry(t *testing.T) {
	event := labelJoinEvent()
	retry := event.Key
	retry.TestAttempt++
	labels := map[Key]string{event.Key: "flaky", retry: "non_flaky"}
	report := Attribute([]Observation{event}, labels)
	if got := ReconcileLabels(report, labels); got != (LabelJoin{Matched: 1, LabelOnly: 1}) {
		t.Fatalf("unexpected counts: %+v", got)
	}
	if report.Incomplete || report.KnownFlakyMS == nil || *report.KnownFlakyMS != 8 {
		t.Fatal("expected complete attribution of the observed attempt")
	}
}

func TestReconcileLabelsExactKey(t *testing.T) {
	event := labelJoinEvent()
	for name, change := range map[string]func(*Key){
		"Repo":         func(k *Key) { k.Repo += "-other" },
		"HeadSHA":      func(k *Key) { k.HeadSHA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa" },
		"Runner":       func(k *Key) { k.Runner = "jest" },
		"RunID":        func(k *Key) { k.RunID += "-other" },
		"RunAttemptID": func(k *Key) { k.RunAttemptID += "-other" },
		"TestID":       func(k *Key) { k.TestID += "_other" },
		"TestAttempt":  func(k *Key) { k.TestAttempt++ },
	} {
		t.Run(name, func(t *testing.T) {
			other := event.Key
			change(&other)
			labels := map[Key]string{other: "flaky"}
			report := Attribute([]Observation{event}, labels)
			if got := ReconcileLabels(report, labels); got != (LabelJoin{ObservationOnly: 1, LabelOnly: 1}) {
				t.Fatalf("unexpected counts: %+v", got)
			}
		})
	}
}

func TestReconcileLabelsPresenceOnly(t *testing.T) {
	event := labelJoinEvent()
	labels := map[Key]string{event.Key: ""}
	report := Attribute([]Observation{event}, labels)
	if got := ReconcileLabels(report, labels); got != (LabelJoin{Matched: 1}) || !report.Incomplete || report.KnownFlakyMS != nil {
		t.Fatalf("empty label must match without attribution: %+v", got)
	}
	if ReconcileLabels(Report{}, nil) != (LabelJoin{}) {
		t.Fatal("expected zero counts for empty inputs")
	}
}

func TestReconcileLabelsOrderAndPurity(t *testing.T) {
	event := labelJoinEvent()
	variant, other, missing := event, event, event
	variant.Result = "passed"
	other.TestAttempt++
	missing.TestID = ""
	events := []Observation{event, variant, event, other, other, missing, missing}
	labels := map[Key]string{event.Key: "flaky", missing.Key: "non_flaky"}
	want := LabelJoin{Matched: 1, ObservationOnly: 1, LabelOnly: 1, MissingIdentityRows: 2}
	for _, order := range []string{"forward", "reverse"} {
		t.Run(order, func(t *testing.T) {
			report := Attribute(events, labels)
			before := Attribute(events, labels)
			original := maps.Clone(labels)
			if got := ReconcileLabels(report, labels); got != want {
				t.Fatalf("got %+v, want %+v", got, want)
			}
			if !reflect.DeepEqual(report, before) || !maps.Equal(labels, original) {
				t.Fatal("reconciliation mutated its inputs")
			}
		})
		slices.Reverse(events)
	}
}

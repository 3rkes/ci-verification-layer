package wasteflake

import (
	"maps"
	"math"
	"reflect"
	"slices"
	"testing"
)

func TestMeasureUnclassifiedTime(t *testing.T) {
	event := func(id string, ms int64) Observation {
		return Observation{Key: Key{Repo: "example/widgets", HeadSHA: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", Runner: "pytest", RunID: "r", RunAttemptID: "a", TestID: id, TestAttempt: 1}, DurationMS: &ms}
	}
	missing, unsupported := event("missing", 7), event("unsupported", 3)
	flaky, stable := event("flaky", 11), event("stable", 13)
	absent := event("absent", 0)
	absent.DurationMS = nil
	excluded := []Observation{flaky, stable, event("", 19), event("conflict", 2), event("conflict", 4), absent, event("negative", -1)}
	labels := map[Key]string{flaky.Key: "flaky", stable.Key: "non_flaky", unsupported.Key: "Flaky"}
	max, one := event("max", math.MaxInt64), event("one", 1)
	var ten, zero, seven, limit int64 = 10, 0, 7, math.MaxInt64
	for _, tc := range []struct {
		name   string
		events []Observation
		labels map[Key]string
		want   UnclassifiedTime
	}{
		{"redeliveries_and_exclusions", slices.Concat(excluded, []Observation{missing, unsupported, missing, unsupported}), labels, UnclassifiedTime{MissingLabels: 1, UnsupportedLabels: 1, UnresolvedMS: &ten}},
		{"no_measurement", excluded, labels, UnclassifiedTime{}},
		{"measured_zero", []Observation{event("zero", 0)}, nil, UnclassifiedTime{MissingLabels: 1, UnresolvedMS: &zero}},
		{"exact_max", []Observation{max}, nil, UnclassifiedTime{MissingLabels: 1, UnresolvedMS: &limit}},
		{"overflow_preserves_counts", []Observation{max, one, event("zero", 0)}, map[Key]string{one.Key: ""}, UnclassifiedTime{MissingLabels: 2, UnsupportedLabels: 1, Overflow: true}},
		{"known_flaky_overflow", []Observation{max, one, missing}, map[Key]string{max.Key: "flaky", one.Key: "flaky"}, UnclassifiedTime{MissingLabels: 1, UnresolvedMS: &seven}},
	} {
		t.Run(tc.name+"/order_and_input_integrity", func(t *testing.T) {
			events := slices.Clone(tc.events)
			for range 2 {
				report := Attribute(events, tc.labels)
				before := Attribute(events, tc.labels)
				classes := maps.Clone(tc.labels)
				got := MeasureUnclassifiedTime(report, tc.labels)
				if !reflect.DeepEqual(got, tc.want) {
					t.Errorf("got %+v, want %+v", got, tc.want)
				}
				if !reflect.DeepEqual(report, before) || !maps.Equal(tc.labels, classes) {
					t.Fatal("report or labels changed")
				}
				slices.Reverse(events)
			}
		})
	}
}

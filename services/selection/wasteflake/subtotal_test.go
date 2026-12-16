package wasteflake

import (
	"math"
	"reflect"
	"slices"
	"testing"
)

func TestAttributeWithSubtotalStatus(t *testing.T) {
	var max, one, seven, zero, negative int64 = math.MaxInt64, 1, 7, 0, -1
	a := Key{Repo: "example/widgets", HeadSHA: "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", Runner: "pytest", RunID: "run-11", RunAttemptID: "attempt-1", TestID: "a", TestAttempt: 1}
	b := a
	b.TestID = "b"
	first := Observation{Key: a, DurationMS: &max}
	second := Observation{Key: b, DurationMS: &one}
	both := map[Key]string{a: "flaky", b: "flaky"}
	for _, tc := range []struct {
		name       string
		events     []Observation
		classes    map[Key]string
		status     SubtotalStatus
		ms         *int64
		incomplete bool
		entries    int
	}{
		{"overflow", []Observation{first, second}, both, SubtotalOverflow, nil, true, 2},
		{"exact_max", []Observation{first}, both, SubtotalMeasured, &max, false, 1},
		{"redelivery", []Observation{first, first}, both, SubtotalMeasured, &max, false, 1},
		{"non_flaky", []Observation{first}, map[Key]string{a: "non_flaky"}, SubtotalUnavailable, nil, false, 1},
		{"conflict", []Observation{first, {Key: a, DurationMS: &one}}, both, SubtotalUnavailable, nil, true, 1},
		{"partial", []Observation{{Key: a}, {Key: b, DurationMS: &seven}}, both, SubtotalMeasured, &seven, true, 2},
		{"zero", []Observation{{Key: a, DurationMS: &zero}}, both, SubtotalMeasured, &zero, false, 1},
		{"invalid_durations", []Observation{{Key: a}, {Key: b, DurationMS: &negative}}, both, SubtotalUnavailable, nil, true, 2},
		{"unclassified", []Observation{first}, nil, SubtotalUnavailable, nil, true, 1},
		{"empty", nil, nil, SubtotalUnavailable, nil, true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reversed := slices.Clone(tc.events)
			slices.Reverse(reversed)
			for i, events := range [][]Observation{tc.events, reversed} {
				want := Attribute(events, tc.classes)
				got, status := AttributeWithSubtotalStatus(events, tc.classes)
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("order %d: report differs from Attribute: got %+v, want %+v", i, got, want)
				}
				if status != tc.status || !reflect.DeepEqual(got.KnownFlakyMS, tc.ms) || got.Incomplete != tc.incomplete || len(got.Entries) != tc.entries {
					t.Errorf("order %d: got %s, %+v; want %s, incomplete=%t, entries=%d, subtotal=%v", i, status, got, tc.status, tc.incomplete, tc.entries, tc.ms)
				}
			}
		})
	}
}

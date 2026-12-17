package wasteflake

import (
	"reflect"
	"testing"
)

func TestCountConflicts(t *testing.T) {
	key := Key{"example/widgets", "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "pytest", "run-1", "attempt-1", "test_a", 1}
	base := Observation{Key: key, Result: "passed", ObservedAt: "2026-11-01T10:00:00Z"}
	failed, later, measured, covered := base, base, base, base
	failed.Result = "failed"
	later.ObservedAt = "2026-11-01T10:00:01Z"
	measured.DurationMS = new(int64)
	covered.Coverage = []string{}
	second, secondFailure := base, failed
	second.TestID, secondFailure.TestID = "test_b", "test_b"
	a, b := measured, measured
	a.Coverage, b.Coverage = []string{"a.go"}, []string{"a.go"}
	b.DurationMS = new(int64)
	changed := b
	changed.Coverage = []string{"b.go"}

	for _, tc := range []struct {
		name   string
		events []Observation
		want   ConflictCounts
	}{
		{"ThreeVariants", []Observation{base, failed, later, failed}, ConflictCounts{ConflictingKeys: 1, Result: 1, ObservedAt: 1}},
		{"ReorderedVariants", []Observation{failed, later, base, failed}, ConflictCounts{ConflictingKeys: 1, Result: 1, ObservedAt: 1}},
		{"NilVsZeroDuration", []Observation{base, measured}, ConflictCounts{ConflictingKeys: 1, DurationMS: 1}},
		{"NilVsEmptyCoverage", []Observation{base, covered}, ConflictCounts{ConflictingKeys: 1, Coverage: 1}},
		{"EqualValuesAndRedeliveries", []Observation{a, b, a}, ConflictCounts{}},
		{"EqualDurationDifferentCoverage", []Observation{a, changed}, ConflictCounts{ConflictingKeys: 1, Coverage: 1}},
		{"MultipleKeys", []Observation{base, failed, later, second, secondFailure}, ConflictCounts{ConflictingKeys: 2, Result: 2, ObservedAt: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			report := Attribute(tc.events, nil)
			before := Attribute(tc.events, nil)
			if got := CountConflicts(report.Entries); got != tc.want {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
			if !reflect.DeepEqual(report, before) {
				t.Fatal("diagnostic changed attribution")
			}
		})
	}
}

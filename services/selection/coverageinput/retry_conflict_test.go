package coverageinput

import (
	"maps"
	"reflect"
	"slices"
	"testing"
)

func TestRetryCoverageUnionAcrossOutcomes(t *testing.T) {
	run := fixture("go", "TestRetry")
	failed := delivery(run, "TestRetry", "shared.go", "failed.go")
	failed["result"] = "failed"
	passed := delivery(run, "TestRetry", "passed.go", "shared.go")
	passed["test_attempt"] = 2

	first, second := wire(t, failed), wire(t, passed)
	want := []Test{{ID: "TestRetry", Coverage: []string{"failed.go", "passed.go", "shared.go"}}}
	for name, events := range map[string][][]byte{
		"failure first": {first, second},
		"pass first":    {second, first},
	} {
		t.Run(name, func(t *testing.T) {
			got := Normalize(run, events)
			if !got.Usable || len(got.Reasons) != 0 || !reflect.DeepEqual(got.Tests, want) {
				t.Fatalf("want usable union %v, got %+v", want, got)
			}
		})
	}
}

func TestRetryConflictCannotBeRepaired(t *testing.T) {
	run := fixture("go", "TestRetry", "TestSibling")
	first := delivery(run, "TestRetry", "first.go")
	first["result"] = "failed"
	retry := delivery(run, "TestRetry", "retry.go")
	retry["test_attempt"] = 2
	sibling := delivery(run, "TestSibling", "sibling.go")
	want := []Test{
		{ID: "TestRetry", Coverage: nil},
		{ID: "TestSibling", Coverage: []string{"sibling.go"}},
	}

	for _, tc := range []struct {
		field string
		value any
	}{
		{"result", "passed"},
		{"coverage", []string{"different.go"}},
	} {
		t.Run(tc.field, func(t *testing.T) {
			conflict := maps.Clone(first)
			conflict[tc.field] = tc.value
			got := Normalize(run, [][]byte{
				wire(t, sibling), wire(t, first), wire(t, conflict), wire(t, retry),
			})
			if got.Usable || !slices.Equal(got.Reasons, []string{"conflicting_duplicate"}) ||
				!reflect.DeepEqual(got.Tests, want) {
				t.Fatalf("want only conflicting_duplicate and tests %v, got %+v", want, got)
			}
		})
	}
}

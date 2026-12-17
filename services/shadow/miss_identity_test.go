package shadow

import (
	"reflect"
	"testing"
)

func TestComputeMissesRejectsBlankIDs(t *testing.T) {
	const blank = " \t\n\u2003"
	failure := TestResult{TestID: "omitted", Outcome: Failed}
	invalid := TestResult{TestID: blank, Outcome: Failed}
	for _, tt := range []struct {
		name     string
		selected []string
		full     []TestResult
	}{
		{"selection", []string{"keep", " "}, []TestResult{failure}},
		{"result", []string{}, []TestResult{invalid}},
		{"matching blanks", []string{blank}, []TestResult{invalid}},
		{"late failure", []string{}, []TestResult{failure, invalid}},
		{"late pass", []string{}, []TestResult{failure, {TestID: "\t", Outcome: Passed}}},
		{"skipped", []string{}, []TestResult{{TestID: "\u2003", Outcome: Skipped}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := ComputeMisses(tt.selected, tt.full); err == nil || got != nil {
				t.Fatalf("got (%v, %v), want nil misses and an error", got, err)
			}
		})
	}
}

func TestComputeMissesPreservesExactIDs(t *testing.T) {
	got, err := ComputeMisses([]string{" test "}, []TestResult{
		{TestID: "test", Outcome: Failed, Flaky: true},
		{TestID: " test ", Outcome: Failed},
		{TestID: "test ", Outcome: Failed},
		{TestID: "test", Outcome: Failed},
	})
	want := []Miss{{TestID: "test", Flaky: true}, {TestID: "test "}, {TestID: "test"}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got (%#v, %v), want (%#v, nil)", got, err, want)
	}
}

package selection_test

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection"
)

func TestOpaqueIdentity1373(t *testing.T) {
	const (
		composed   = "caf\u00e9"
		decomposed = "cafe\u0301"
		padded     = " run "
		plain      = "run"
		upper      = "Case"
		lower      = "case"
		unobserved = "new"
	)
	all := []string{padded, upper, decomposed, composed, lower, unobserved, plain}
	for _, tc := range []struct {
		name, path string
		want       selection.Result
	}{
		{"direct_and_importer", "a.go", selection.Result{
			SelectedTests: []string{padded, upper, composed, unobserved},
			SkippedTests: []selection.SkippedTest{
				{TestID: decomposed, Reason: selection.SkipOutsideChange},
				{TestID: lower, Reason: selection.SkipOutsideChange},
				{TestID: plain, Reason: selection.SkipOutsideChange},
			},
			UncoveredFiles: []string{},
		}},
		{"other_path", "b.go", selection.Result{
			SelectedTests: []string{decomposed, lower, unobserved, plain},
			SkippedTests: []selection.SkippedTest{
				{TestID: padded, Reason: selection.SkipOutsideChange},
				{TestID: upper, Reason: selection.SkipOutsideChange},
				{TestID: composed, Reason: selection.SkipOutsideChange},
			},
			UncoveredFiles: []string{},
		}},
		{"unknown", "unknown.go", selection.Result{
			SelectedTests:   all,
			SkippedTests:    []selection.SkippedTest{},
			UncoveredFiles:  []string{"unknown.go"},
			FullSuite:       true,
			FullSuiteReason: selection.RunAllUncoveredChange,
		}},
	} {
		for _, order := range []string{"original", "reversed"} {
			t.Run(tc.name+"/"+order, func(t *testing.T) {
				in := selection.Input{
					ChangedFiles: []string{tc.path},
					Tests:        slices.Clone(all),
					Coverage: map[string][]string{
						"a.go":        {composed, upper},
						"importer.go": {padded},
						"b.go":        {plain, lower, decomposed},
					},
					Imports: map[string][]string{"importer.go": {"a.go"}},
				}
				if order == "reversed" {
					slices.Reverse(in.Tests)
					for _, ids := range in.Coverage {
						slices.Reverse(ids)
					}
				}
				got, err := selection.Select(in)
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(got, tc.want) {
					t.Fatalf("Select = %#v, want %#v", got, tc.want)
				}
				data, err := json.Marshal(got)
				if err != nil {
					t.Fatal(err)
				}
				var decoded selection.Result
				if err := json.Unmarshal(data, &decoded); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(decoded, tc.want) {
					t.Fatalf("JSON round-trip = %#v, want %#v", decoded, tc.want)
				}
			})
		}
	}
}

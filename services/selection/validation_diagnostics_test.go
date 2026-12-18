package selection

import (
	"reflect"
	"testing"
)

func checkValidationDiagnostic(t *testing.T, in Input, want string) {
	t.Helper()
	got, err := Select(in)
	if err == nil || err.Error() != want {
		t.Errorf("error = %v, want %q", err, want)
	}
	if !reflect.DeepEqual(got, Result{}) {
		t.Errorf("invalid input returned %#v, want zero result", got)
	}
}

func TestValidationErrorsOmitInventoryAndCoverageIdentifiers(t *testing.T) {
	for _, tc := range []struct {
		name   string
		tests  []string
		member string
		want   string
	}{
		{"control", []string{"known", "private\nname"}, "known", "selection: invalid test ID"},
		{"encoding", []string{"known", "private\xff"}, "known", "selection: invalid test ID"},
		{"blank", []string{"known", "  "}, "known", "selection: invalid test ID"},
		{"duplicate", []string{"private", "private"}, "private", "selection: duplicate test ID"},
		{"unknown", []string{"known"}, "private-member", "selection: coverage names unknown test"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkValidationDiagnostic(t, Input{Tests: tc.tests, Coverage: map[string][]string{"private/file.go": {tc.member}}, Imports: map[string][]string{}}, tc.want)
		})
	}
}

func TestInvalidPathDiagnosticsOmitEveryPathSource(t *testing.T) {
	const bad = "../private/file.go"
	for _, tc := range []struct {
		name   string
		change func(*Input)
	}{
		{"changed", func(in *Input) { in.ChangedFiles = []string{bad} }},
		{"late", func(in *Input) { in.ChangedFiles = []string{"uncovered.go", "covered.go", bad} }},
		{"coverage", func(in *Input) { in.Coverage[bad] = []string{"known"} }},
		{"importer", func(in *Input) { in.Imports[bad] = []string{"covered.go"} }},
		{"dependency", func(in *Input) { in.Imports["caller.go"] = []string{"covered.go", bad} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := Input{Tests: []string{"known"}, ChangedFiles: []string{"covered.go"}, Coverage: map[string][]string{"covered.go": {"known"}}, Imports: map[string][]string{}}
			tc.change(&in)
			checkValidationDiagnostic(t, in, "selection: invalid repository-relative file path")
		})
	}
}

func TestDiagnosticControlsPreserveSelectionEvidence(t *testing.T) {
	in := Input{Tests: []string{"other", "direct"}, ChangedFiles: []string{"source.go"}, Coverage: map[string][]string{"source.go": {"direct"}, "other.go": {"other"}}, Imports: map[string][]string{}}
	want := Result{SelectedTests: []string{"direct"}, SkippedTests: []SkippedTest{{TestID: "other", Reason: "outside_changed_coverage_and_reverse_import_closure"}}, UncoveredFiles: []string{}}
	if got, err := Select(in); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("subset = %#v, %v, want %#v", got, err, want)
	}
	in.Coverage = map[string][]string{}
	want = Result{SelectedTests: []string{"direct", "other"}, SkippedTests: []SkippedTest{}, UncoveredFiles: []string{"source.go"}, FullSuite: true, FullSuiteReason: "changed_file_without_direct_coverage"}
	if got, err := Select(in); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("full suite = %#v, %v, want %#v", got, err, want)
	}
	in.Coverage = nil
	checkValidationDiagnostic(t, in, "selection: coverage and import snapshots must be present")
}

// Package selection chooses tests from supplied coverage and import data.
// It does not read a checkout, resolve imports, or run tests.
package selection

import (
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	// SkipOutsideChange is the persisted reason for skipping a test whose observed
	// coverage is outside both the changed paths and their transitive importers.
	SkipOutsideChange = "outside_changed_coverage_and_reverse_import_closure"
	// RunAllUncoveredChange means that one or more changed paths lack direct coverage.
	RunAllUncoveredChange = "changed_file_without_direct_coverage"
	// RunAllNoChanges means there are no changed paths to evaluate.
	RunAllNoChanges = "no_changed_files"
)

// Input contains provisional, per-repo, per-runner types. Paths are canonical
// slash-separated repository-relative file paths; IDs are opaque runner IDs.
// Tests is the complete inventory, including tests absent from Coverage. Imports
// maps importer -> imported files, already resolved by the producer. A non-nil
// empty map is an explicit graph with no edges, not a missing snapshot.
type Input struct {
	ChangedFiles []string
	Tests        []string
	Coverage     map[string][]string
	Imports      map[string][]string
}

// SkippedTest records the rule that excluded a particular test.
type SkippedTest struct {
	TestID string `json:"test_id"`
	Reason string `json:"reason"`
}

// Result partitions the inventory into selected tests and explicit skips.
// All lists are ordered by path or test ID. A full-suite result has no skips.
type Result struct {
	SelectedTests   []string      `json:"selected_tests"`
	SkippedTests    []SkippedTest `json:"skipped_tests"`
	UncoveredFiles  []string      `json:"uncovered_files"`
	FullSuite       bool          `json:"full_suite"`
	FullSuiteReason string        `json:"full_suite_reason,omitempty"`
}

// Select includes tests covering any changed file or any file that transitively
// imports it. Tests with no recorded coverage always run. A graph connection is
// not a substitute for direct coverage of a changed path. If the input is
// invalid, disregard the result and run the full suite in the caller.
func Select(input Input) (Result, error) {
	if len(input.Tests) == 0 {
		return Result{}, fmt.Errorf("selection: test inventory is missing or empty")
	}
	if input.Coverage == nil || input.Imports == nil {
		return Result{}, fmt.Errorf("selection: coverage and import snapshots must be present")
	}

	selected := make(map[string]bool, len(input.Tests))
	for _, id := range input.Tests {
		if strings.TrimSpace(id) == "" || !utf8.ValidString(id) || strings.ContainsFunc(id, unicode.IsControl) {
			return Result{}, fmt.Errorf("selection: invalid test ID %q", id)
		}
		if _, exists := selected[id]; exists {
			return Result{}, fmt.Errorf("selection: duplicate test ID %q", id)
		}
		selected[id] = false
	}

	observed := make(map[string]bool, len(input.Tests))
	for file, ids := range input.Coverage {
		if err := validatePath(file); err != nil {
			return Result{}, err
		}
		for _, id := range ids {
			if _, exists := selected[id]; !exists {
				return Result{}, fmt.Errorf("selection: coverage for %q names unknown test %q", file, id)
			}
			observed[id] = true
		}
	}
	reverse := make(map[string][]string, len(input.Imports))
	for importer, dependencies := range input.Imports {
		if err := validatePath(importer); err != nil {
			return Result{}, err
		}
		for _, dependency := range dependencies {
			if err := validatePath(dependency); err != nil {
				return Result{}, err
			}
			reverse[dependency] = append(reverse[dependency], importer)
		}
	}

	result := Result{SelectedTests: []string{}, SkippedTests: []SkippedTest{}, UncoveredFiles: []string{}}
	visited := make(map[string]bool)
	var pending []string
	for _, file := range input.ChangedFiles {
		if err := validatePath(file); err != nil {
			return Result{}, err
		}
		if visited[file] {
			continue
		}
		visited[file] = true
		pending = append(pending, file)
		if len(input.Coverage[file]) == 0 {
			result.UncoveredFiles = append(result.UncoveredFiles, file)
		}
	}
	sort.Strings(result.UncoveredFiles)

	all := append([]string(nil), input.Tests...)
	sort.Strings(all)
	switch {
	case len(pending) == 0:
		result.FullSuiteReason = RunAllNoChanges
	case len(result.UncoveredFiles) > 0:
		result.FullSuiteReason = RunAllUncoveredChange
	}
	if result.FullSuiteReason != "" {
		result.FullSuite = true
		result.SelectedTests = all
		return result, nil
	}

	// Mark each path on enqueue so cycles and converging import paths cannot
	// revisit a file. Walk imports in reverse, never toward its dependencies.
	for i := 0; i < len(pending); i++ {
		file := pending[i]
		for _, id := range input.Coverage[file] {
			selected[id] = true
		}
		for _, importer := range reverse[file] {
			if !visited[importer] {
				visited[importer] = true
				pending = append(pending, importer)
			}
		}
	}
	for _, id := range all {
		switch {
		case selected[id] || !observed[id]:
			result.SelectedTests = append(result.SelectedTests, id)
		default:
			result.SkippedTests = append(result.SkippedTests, SkippedTest{TestID: id, Reason: SkipOutsideChange})
		}
	}
	return result, nil
}

func validatePath(file string) error {
	if file == "." || !fs.ValidPath(file) || strings.ContainsAny(file, "\\:") || strings.ContainsFunc(file, unicode.IsControl) {
		return fmt.Errorf("selection: path %q is not a canonical repository-relative file path", file)
	}
	return nil
}

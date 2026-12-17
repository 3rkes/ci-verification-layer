package shadow

import (
	"fmt"
	"strings"
)

// Outcome is the normalized outcome of one full-run test result. Test-level
// errors that are real failures must be normalized to Failed; an incomplete
// full run is not a set of successful test results.
type Outcome string

const (
	Passed  Outcome = "passed"
	Failed  Outcome = "failed"
	Skipped Outcome = "skipped"
)

// TestResult identifies a reported test execution. Flaky is metadata, not an
// exemption from miss accounting. The caller supplies complete full-run data
// for the same selection decision and canonical test IDs on both sides.
type TestResult struct {
	TestID  string
	Outcome Outcome
	Flaky   bool
}

// Miss is a provisional local record until the shared miss.v1 contract lands.
// PR and culprit attribution belong to the calling workflow, not this join.
type Miss struct {
	TestID string `json:"test_id"`
	Flaky  bool   `json:"flaky"`
}

// ComputeMisses returns every failed result whose test ID selection omitted,
// in full-run result order. Repeated failed result rows are not silently
// collapsed, even when their ID matches. Incoming delivery deduplication, if
// needed, is the caller's responsibility, based on full evidence identity.
// IDs must be nonblank and are compared exactly, including surrounding whitespace.
// A nil input means evidence was not supplied. Use a non-nil empty slice for
// a known-empty selection or report. An error is not zero-miss evidence.
func ComputeMisses(selected []string, fullRun []TestResult) ([]Miss, error) {
	if selected == nil || fullRun == nil {
		return nil, fmt.Errorf("missing selection or full-run results")
	}
	run := make(map[string]struct{}, len(selected))
	for i, id := range selected {
		if strings.TrimSpace(id) == "" {
			return nil, fmt.Errorf("selection test %d: empty test ID", i)
		}
		run[id] = struct{}{}
	}

	misses := make([]Miss, 0)
	for i, result := range fullRun {
		if strings.TrimSpace(result.TestID) == "" {
			return nil, fmt.Errorf("full-run result %d: empty test ID", i)
		}
		switch result.Outcome {
		case Passed, Skipped:
			continue
		case Failed:
			if _, selected := run[result.TestID]; !selected {
				misses = append(misses, Miss{TestID: result.TestID, Flaky: result.Flaky})
			}
		default:
			return nil, fmt.Errorf("full-run result %d: unknown outcome %q", i, result.Outcome)
		}
	}
	return misses, nil
}

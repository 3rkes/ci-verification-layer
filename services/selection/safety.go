package selection

import (
	"context"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
)

// SafetyInputs are provisional, revision-matched metadata. The caller resolves
// the recent-failure window, user marks and repository-specific build/CI paths.
// AdditionalSelected is the set selected by other layers; SkipReasons can
// supply their explanations for remaining skips. Nil lists mean known empty.
// An unavailable input must be propagated as Failure. Transport and its
// three-second deadline are enforced by the CLI.
type SafetyInputs struct {
	AdditionalSelected, RecentlyFailed, AlwaysRun, ConfigPaths []string
	SkipReasons                                                map[string]string
	Confidence                                                 *float64
	Failure                                                    error
}

// SafetyResult records each applicable test-level rule. On a full run the
// suite reason applies to every test. On error FullSuite instructs the caller
// to invoke the native full suite even when the inventory itself is unusable.
type SafetyResult struct {
	Result
	TestReasons map[string][]string `json:"test_reasons,omitempty"`
}

// SelectWithSafety applies safety rules after coverage/import selection.
// threshold is supplied by the caller on every call. Both bounds are inclusive.
func SelectWithSafety(in Input, safety SafetyInputs, threshold float64) (SafetyResult, error) {
	fallback := func(reason string, err error) (SafetyResult, error) {
		return SafetyResult{Result: Result{FullSuite: true, FullSuiteReason: reason}}, err
	}
	if safety.Failure != nil {
		if errors.Is(safety.Failure, context.DeadlineExceeded) {
			return fallback("upstream_timeout", safety.Failure)
		}
		return fallback("upstream_failure", safety.Failure)
	}
	base, err := Select(in)
	if err != nil {
		return fallback("invalid_snapshot", err)
	}
	known := make(map[string]bool, len(in.Tests))
	for _, id := range in.Tests {
		known[id] = true
	}
	for _, ids := range [][]string{safety.AdditionalSelected, safety.RecentlyFailed, safety.AlwaysRun} {
		for _, id := range ids {
			if !known[id] {
				return fallback("invalid_safety_input", fmt.Errorf("unknown safety test %q", id))
			}
		}
	}
	for id, reason := range safety.SkipReasons {
		if !known[id] || strings.TrimSpace(reason) == "" {
			return fallback("invalid_safety_input", fmt.Errorf("invalid skip evidence for %q", id))
		}
	}
	config := make(map[string]bool)
	for _, file := range safety.ConfigPaths {
		if err := validatePath(file); err != nil {
			return fallback("invalid_safety_input", err)
		}
		config[file] = true
	}
	if safety.Confidence == nil || !unitInterval(*safety.Confidence) || !unitInterval(threshold) {
		return fallback("invalid_confidence", fmt.Errorf("confidence and threshold must be present and in [0,1]"))
	}
	for _, file := range in.ChangedFiles {
		if config[file] || safetyConfig(file) {
			base.FullSuiteReason = "configuration_changed"
			break
		}
	}
	if base.FullSuiteReason == "" && *safety.Confidence < threshold {
		base.FullSuiteReason = "low_confidence"
	}
	if base.FullSuiteReason != "" {
		base.FullSuite = true
		base.SelectedTests = slices.Sorted(slices.Values(in.Tests))
		base.SkippedTests = []SkippedTest{}
		return SafetyResult{Result: base}, nil
	}
	reasons := make(map[string][]string)
	add := func(id, reason string) {
		if !slices.Contains(reasons[id], reason) {
			reasons[id] = append(reasons[id], reason)
		}
	}
	for _, file := range in.ChangedFiles {
		for _, id := range in.Coverage[file] {
			add(id, "covers_changed_file")
		}
	}
	for _, id := range safety.AdditionalSelected {
		add(id, "prior_selection")
	}
	for _, id := range safety.RecentlyFailed {
		add(id, "recent_failure")
	}
	for _, id := range safety.AlwaysRun {
		add(id, "always_run")
	}
	skips := base.SkippedTests[:0]
	for _, skip := range base.SkippedTests {
		if len(reasons[skip.TestID]) > 0 {
			base.SelectedTests = append(base.SelectedTests, skip.TestID)
			continue
		}
		if reason, ok := safety.SkipReasons[skip.TestID]; ok {
			skip.Reason = reason
		}
		skips = append(skips, skip)
	}
	base.SkippedTests = skips
	slices.Sort(base.SelectedTests)
	return SafetyResult{Result: base, TestReasons: reasons}, nil
}

func unitInterval(v float64) bool { return v >= 0 && v <= 1 }

// Common configuration for launch runners. ConfigPaths extends this list
// with arbitrary custom paths identified by the metadata producer.
func safetyConfig(file string) bool {
	if strings.HasPrefix(file, ".github/workflows/") || strings.HasPrefix(file, ".github/actions/") {
		return true
	}
	name := path.Base(file)
	switch name {
	case "Makefile", "GNUmakefile", "Dockerfile", "package.json", "package-lock.json", "npm-shrinkwrap.json", "pnpm-workspace.yaml", "pnpm-lock.yaml", "bun.lockb", "go.mod", "go.sum", "go.work", "go.work.sum", "pyproject.toml", "setup.py", "setup.cfg", "tox.ini", "pytest.ini", "Pipfile", "requirements.txt", "tsconfig.json", "action.yml", "action.yaml":
		return true
	}
	for _, prefix := range []string{"vite.config.", "vitest.config.", "webpack.config.", "jest.config.", "rollup.config.", "tsconfig."} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return strings.HasSuffix(name, ".lock")
}

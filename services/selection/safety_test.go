package selection

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"os"
	"reflect"
	"slices"
	"testing"
)

func TestSafetyRules(t *testing.T) {
	const source = "app.go"
	for _, tc := range []struct {
		name, file, full string
		mutate           func(*SafetyInputs)
		promote          string
		bad              bool
	}{
		{name: "changed coverage at threshold", file: source},
		{name: "recent failure", file: source, mutate: func(s *SafetyInputs) { s.RecentlyFailed = []string{"b"} }, promote: "recent_failure"},
		{name: "always run", file: source, mutate: func(s *SafetyInputs) { s.AlwaysRun = []string{"b"} }, promote: "always_run"},
		{name: "build", file: "web/package.json", full: "configuration_changed"},
		{name: "lock", file: "pkg/go.sum", full: "configuration_changed"},
		{name: "CI", file: ".github/workflows/test.yml", full: "configuration_changed"},
		{name: "custom build", file: "build/custom.sh", mutate: func(s *SafetyInputs) { s.ConfigPaths = []string{"build/custom.sh"} }, full: "configuration_changed"},
		{name: "unknown", file: "new.go", full: RunAllUncoveredChange},
		{name: "explicit empty coverage", file: "empty.go", full: RunAllUncoveredChange},
		{name: "low confidence", file: source, mutate: func(s *SafetyInputs) { *s.Confidence = 0.49 }, full: "low_confidence"},
		{name: "NaN", file: source, mutate: func(s *SafetyInputs) { *s.Confidence = math.NaN() }, full: "invalid_confidence", bad: true},
		{name: "absent score", file: source, mutate: func(s *SafetyInputs) { s.Confidence = nil }, full: "invalid_confidence", bad: true},
		{name: "API failure", file: source, mutate: func(s *SafetyInputs) { s.Failure = errors.New("unavailable") }, full: "upstream_failure", bad: true},
		{name: "API timeout", file: source, mutate: func(s *SafetyInputs) { s.Failure = context.DeadlineExceeded }, full: "upstream_timeout", bad: true},
		{name: "unknown forced ID", file: source, mutate: func(s *SafetyInputs) { s.AlwaysRun = []string{"b", "other"} }, full: "invalid_safety_input", bad: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			score := 0.5
			in := Input{Tests: []string{"d", "b", "c", "a", "e"}, ChangedFiles: []string{tc.file}, Coverage: map[string][]string{"lib.go": {"c"}, "rest.go": {"b", "d", "e"}, "empty.go": {}}, Imports: map[string][]string{"lib.go": {tc.file}}}
			if tc.file != "new.go" && tc.file != "empty.go" {
				in.Coverage[tc.file] = []string{"a"}
			}
			s := SafetyInputs{Confidence: &score, AdditionalSelected: []string{"d"}, SkipReasons: map[string]string{"e": "model_score"}}
			if tc.mutate != nil {
				tc.mutate(&s)
			}
			got, err := SelectWithSafety(in, s, 0.5)
			if (err != nil) != tc.bad || got.FullSuiteReason != tc.full || got.FullSuite != (tc.full != "") {
				t.Fatalf("got %+v, %v", got, err)
			}
			if tc.bad {
				if len(got.SelectedTests)+len(got.SkippedTests) != 0 {
					t.Fatal("partial selection on error")
				}
				return
			}
			requirePartition(t, in.Tests, got.Result)
			if got.FullSuite {
				if len(got.SkippedTests) != 0 || !slices.Equal(got.SelectedTests, []string{"a", "b", "c", "d", "e"}) {
					t.Fatal(got)
				}
				return
			}
			want := []string{"a", "c", "d"}
			skips := []SkippedTest{{"b", SkipOutsideChange}, {"e", "model_score"}}
			if tc.promote != "" {
				want = []string{"a", "b", "c", "d"}
				skips = skips[1:]
				if !slices.Equal(got.TestReasons["b"], []string{tc.promote}) {
					t.Fatal(got)
				}
			}
			if !slices.Equal(got.SelectedTests, want) || !slices.Equal(got.SkippedTests, skips) || !slices.Equal(got.TestReasons["a"], []string{"covers_changed_file"}) || !slices.Equal(got.TestReasons["d"], []string{"prior_selection"}) {
				t.Fatal(got)
			}
			slices.Reverse(in.Tests)
			again, err := SelectWithSafety(in, s, 0.5)
			if err != nil || !reflect.DeepEqual(again, got) {
				t.Fatalf("order-dependent: %+v, %v", again, err)
			}
		})
	}
}

func TestSafetyFixtureComparison(t *testing.T) {
	for _, name := range []string{"go", "python", "ts-js"} {
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile("testdata/" + name + ".json")
			if err != nil {
				t.Fatal(err)
			}
			var f fixture
			if err := json.Unmarshal(data, &f); err != nil {
				t.Fatal(err)
			}
			in := Input{ChangedFiles: f.ChangedFiles, Tests: f.Tests, Coverage: f.Coverage, Imports: f.Imports}
			base, err := Select(in)
			if err != nil {
				t.Fatal(err)
			}
			before, missBefore := replayScore(base.SkippedTests, f.RunSeconds, f.HistoricalFailures)
			score := 1.0
			for _, mark := range []bool{false, true} {
				s := SafetyInputs{Confidence: &score}
				if mark {
					s.AlwaysRun = f.WantSkipped
				}
				got, err := SelectWithSafety(in, s, 1)
				if err != nil {
					t.Fatal(err)
				}
				after, missAfter := replayScore(got.SkippedTests, f.RunSeconds, f.HistoricalFailures)
				if (!mark && after != before) || (mark && after != 0) || missBefore != 0 || missAfter != 0 {
					t.Fatal(before, after, missBefore, missAfter)
				}
				t.Logf("fixture mark=%t, saved seconds %d -> %d, simulated misses %d -> %d", mark, before, after, missBefore, missAfter)
			}
		})
	}
}

func TestSafetyRejectsMalformedMetadata(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*Input, *SafetyInputs, *float64)
	}{
		{"threshold NaN", func(_ *Input, _ *SafetyInputs, v *float64) { *v = math.NaN() }},
		{"negative threshold", func(_ *Input, _ *SafetyInputs, v *float64) { *v = -1 }},
		{"score above one", func(_ *Input, s *SafetyInputs, _ *float64) { *s.Confidence = 1.01 }},
		{"infinite score", func(_ *Input, s *SafetyInputs, _ *float64) { *s.Confidence = math.Inf(1) }},
		{"unknown prior selection", func(_ *Input, s *SafetyInputs, _ *float64) { s.AdditionalSelected = []string{"unknown"} }},
		{"invalid skip", func(_ *Input, s *SafetyInputs, _ *float64) { s.SkipReasons = map[string]string{"a": " "} }},
		{"invalid config path", func(_ *Input, s *SafetyInputs, _ *float64) { s.ConfigPaths = []string{"../cfg"} }},
		{"invalid snapshot", func(in *Input, _ *SafetyInputs, _ *float64) { in.Coverage = nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			score, threshold := 0.9, 0.5
			in := Input{ChangedFiles: []string{"x"}, Tests: []string{"a"}, Coverage: map[string][]string{"x": {"a"}}, Imports: map[string][]string{}}
			s := SafetyInputs{Confidence: &score}
			tc.edit(&in, &s, &threshold)
			got, err := SelectWithSafety(in, s, threshold)
			if err == nil || !got.FullSuite || got.FullSuiteReason == "" || len(got.SelectedTests)+len(got.SkippedTests) != 0 {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
}

func TestSafetyOverlappingRules(t *testing.T) {
	score := 0.0
	in := Input{ChangedFiles: []string{"x", "x"}, Tests: []string{"a", "b"}, Coverage: map[string][]string{"x": {"a"}, "y": {"b"}}, Imports: map[string][]string{}}
	s := SafetyInputs{Confidence: &score, RecentlyFailed: []string{"a", "a"}, AlwaysRun: []string{"a"}, SkipReasons: map[string]string{"a": "old reason"}}
	got, err := SelectWithSafety(in, s, 0)
	if err != nil || !slices.Equal(got.TestReasons["a"], []string{"covers_changed_file", "recent_failure", "always_run"}) || !slices.Equal(got.SkippedTests, []SkippedTest{{"b", SkipOutsideChange}}) {
		t.Fatalf("got %+v, %v", got, err)
	}
}

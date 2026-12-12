package selection

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

type fixture struct {
	ChangedFiles           []string            `json:"changed_files"`
	Tests                  []string            `json:"tests"`
	Coverage               map[string][]string `json:"coverage"`
	Imports                map[string][]string `json:"imports"`
	WantSelected           []string            `json:"want_selected"`
	WantSkipped            []string            `json:"want_skipped"`
	RunSeconds             map[string]int      `json:"run_seconds"`
	HistoricalFailures     []string            `json:"historical_failures"`
	WantDirectSavedSeconds int                 `json:"want_direct_saved_seconds"`
	WantDirectMisses       int                 `json:"want_direct_misses"`
	WantGraphSavedSeconds  int                 `json:"want_graph_saved_seconds"`
}

func TestLanguageFixtures(t *testing.T) {
	for _, name := range []string{"go", "python", "ts-js"} {
		t.Run(name, func(t *testing.T) {
			b, err := os.ReadFile("testdata/" + name + ".json")
			if err != nil {
				t.Fatal(err)
			}
			var f fixture
			if err := json.Unmarshal(b, &f); err != nil {
				t.Fatal(err)
			}
			got, err := Select(Input{ChangedFiles: f.ChangedFiles, Tests: f.Tests, Coverage: f.Coverage, Imports: f.Imports})
			if err != nil {
				t.Fatal(err)
			}
			if got.FullSuite || len(got.UncoveredFiles) != 0 {
				t.Fatalf("unexpected fallback: %+v", got)
			}
			if !slices.Equal(got.SelectedTests, f.WantSelected) {
				t.Fatalf("selected %q, want %q", got.SelectedTests, f.WantSelected)
			}
			var skipped []string
			for _, test := range got.SkippedTests {
				skipped = append(skipped, test.TestID)
				if test.Reason != SkipOutsideChange {
					t.Errorf("reason for %q = %q", test.TestID, test.Reason)
				}
			}
			if !slices.Equal(skipped, f.WantSkipped) {
				t.Fatalf("skipped %q, want %q", skipped, f.WantSkipped)
			}
			requirePartition(t, f.Tests, got)

			encoded, err := json.Marshal(got)
			if err != nil {
				t.Fatal(err)
			}
			var stored Result
			if err := json.Unmarshal(encoded, &stored); err != nil || !slices.Equal(stored.SkippedTests, got.SkippedTests) {
				t.Fatalf("skip evidence did not survive encoding: %+v, %v", stored, err)
			}

			// Replay simulated PR results, not customer/production history.
			direct, err := Select(Input{ChangedFiles: f.ChangedFiles, Tests: f.Tests, Coverage: f.Coverage, Imports: map[string][]string{}})
			if err != nil {
				t.Fatal(err)
			}
			ds, dm := replayScore(direct.SkippedTests, f.RunSeconds, f.HistoricalFailures)
			gs, gm := replayScore(got.SkippedTests, f.RunSeconds, f.HistoricalFailures)
			if ds != f.WantDirectSavedSeconds || dm != f.WantDirectMisses || gs != f.WantGraphSavedSeconds || gm != 0 {
				t.Fatalf("direct saved %ds / %d misses; graph saved %ds / %d misses", ds, dm, gs, gm)
			}
			t.Logf("simulated PR: direct saved %ds / %d misses; graph saved %ds / %d misses", ds, dm, gs, gm)
		})
	}
}

func TestUnknownAndUncoveredFilesForceFullSuite(t *testing.T) {
	got, err := Select(Input{
		ChangedFiles: []string{"src/new.ts", "src/known.py", "src/empty.go", "src/new.ts"},
		Tests:        []string{"TestB", "TestA"},
		Coverage:     map[string][]string{"src/known.py": {"TestA"}, "src/empty.go": {}},
		Imports:      map[string][]string{"src/known.py": {"src/new.ts"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !got.FullSuite || got.FullSuiteReason != RunAllUncoveredChange ||
		!slices.Equal(got.SelectedTests, []string{"TestA", "TestB"}) || len(got.SkippedTests) != 0 ||
		!slices.Equal(got.UncoveredFiles, []string{"src/empty.go", "src/new.ts"}) {
		t.Fatalf("expected no skips and both uncovered files, got %+v", got)
	}
	requirePartition(t, []string{"TestB", "TestA"}, got)
}

func TestCyclesMultipleChangesAndUnobservedTests(t *testing.T) {
	input := Input{
		ChangedFiles: []string{"a.go", "a.go", "x.ts"},
		Tests:        []string{"z", "x", "never-observed", "c", "b", "a", "forward-only"},
		Coverage: map[string][]string{
			"a.go": {"a", "a"}, "b.go": {"b"}, "c.py": {"c"},
			"x.ts": {"x"}, "z.js": {"z"}, "helper.go": {"forward-only"},
		},
		Imports: map[string][]string{
			"a.go": {"b.go", "helper.go"}, "b.go": {"a.go", "a.go"},
			"c.py": {"b.go", "x.ts"}, "z.js": {"c.py"},
		},
	}
	want := []string{"a", "b", "c", "never-observed", "x", "z"}
	for i := 0; i < 20; i++ {
		got, err := Select(input)
		if err != nil {
			t.Fatal(err)
		}
		if got.FullSuite || !slices.Equal(got.SelectedTests, want) ||
			!slices.Equal(got.SkippedTests, []SkippedTest{{"forward-only", SkipOutsideChange}}) {
			t.Fatalf("unexpected partition: %+v", got)
		}
		requirePartition(t, input.Tests, got)
	}
	if !slices.Equal(input.Tests, []string{"z", "x", "never-observed", "c", "b", "a", "forward-only"}) {
		t.Fatal("selection changed caller inventory")
	}
}

func TestEmptyChangeListRunsFullSuite(t *testing.T) {
	got, err := Select(Input{Tests: []string{"b", "a"}, Coverage: map[string][]string{}, Imports: map[string][]string{}})
	if err != nil || !got.FullSuite || got.FullSuiteReason != RunAllNoChanges ||
		len(got.SkippedTests) != 0 || !slices.Equal(got.SelectedTests, []string{"a", "b"}) {
		t.Fatalf("expected a full suite on empty changes; got %+v, %v", got, err)
	}
}

func TestBadSnapshotsReturnNoUsableSelection(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(*Input)
	}{
		{"missing inventory", func(in *Input) { in.Tests = nil }},
		{"missing graph", func(in *Input) { in.Imports = nil }},
		{"missing coverage", func(in *Input) { in.Coverage = nil }},
		{"duplicate ID", func(in *Input) { in.Tests = []string{"t", "t"} }},
		{"blank ID", func(in *Input) { in.Tests = []string{" "} }},
		{"non-UTF-8 ID", func(in *Input) { in.Tests = []string{"\xff"} }},
		{"unknown ID in coverage", func(in *Input) { in.Coverage["unrelated.go"] = []string{"unlisted"} }},
		{"absolute changed path", func(in *Input) { in.ChangedFiles[0] = "/a.go" }},
		{"aliased coverage path", func(in *Input) { in.Coverage["./a.go"] = []string{"t"} }},
		{"relative import dependency", func(in *Input) { in.Imports["b.go"] = []string{"../a.go"} }},
		{"backslash importer", func(in *Input) { in.Imports["folder\\a.go"] = []string{"a.go"} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := Input{[]string{"a.go"}, []string{"t"}, map[string][]string{"a.go": {"t"}}, map[string][]string{}}
			tc.edit(&in)
			got, err := Select(in)
			if err == nil || got.SelectedTests != nil || got.SkippedTests != nil {
				t.Fatalf("expected error and no partial selection, got %+v, %v", got, err)
			}
		})
	}
}

func requirePartition(t *testing.T, tests []string, got Result) {
	t.Helper()
	seen := make(map[string]int)
	for _, id := range got.SelectedTests {
		seen[id]++
	}
	for _, skip := range got.SkippedTests {
		if skip.Reason == "" {
			t.Errorf("test %q skipped without a reason", skip.TestID)
		}
		seen[skip.TestID]++
	}
	for _, id := range tests {
		if seen[id] != 1 {
			t.Errorf("test %q appears %d times in the partition", id, seen[id])
		}
		delete(seen, id)
	}
	if len(seen) != 0 {
		t.Errorf("selected or skipped unknown tests: %v", seen)
	}
}

func replayScore(skips []SkippedTest, durations map[string]int, failures []string) (saved, misses int) {
	for _, skipped := range skips {
		saved += durations[skipped.TestID]
		if slices.Contains(failures, skipped.TestID) {
			misses++
		}
	}
	return saved, misses
}

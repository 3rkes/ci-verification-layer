package selection

import (
	"reflect"
	"testing"
)

func TestSelectThreeFileGraphOracle(t *testing.T) {
	files := [...]string{"a.go", "b.go", "c.go"}
	ids := [...]string{"A", "B", "C"}
	edges := [...][2]int{{0, 1}, {0, 2}, {1, 0}, {1, 2}, {2, 0}, {2, 1}}
	for graph := 0; graph < 1<<len(edges); graph++ {
		imports := map[string][]string{}
		var reaches [3][3]bool
		for i := range files {
			reaches[i][i] = true
		}
		for bit, edge := range edges {
			if graph&(1<<bit) != 0 {
				from, to := edge[0], edge[1]
				imports[files[from]] = append(imports[files[from]], files[to])
				reaches[from][to] = true
			}
		}
		// Warshall's algorithm follows imports forward from each measured file.
		for k := range files {
			for i := range files {
				for j := range files {
					reaches[i][j] = reaches[i][j] || (reaches[i][k] && reaches[k][j])
				}
			}
		}
		for changes := 1; changes < 1<<len(files); changes++ {
			in := Input{
				Tests:    []string{"Unobserved", "C", "B", "A"},
				Coverage: map[string][]string{"a.go": {"A"}, "b.go": {"B"}, "c.go": {"C"}},
				Imports:  imports,
			}
			var affected [3]bool
			for j, file := range files {
				if changes&(1<<j) == 0 {
					continue
				}
				in.ChangedFiles = append(in.ChangedFiles, file)
				for i := range ids {
					affected[i] = affected[i] || reaches[i][j]
				}
			}
			want := Result{SkippedTests: []SkippedTest{}, UncoveredFiles: []string{}}
			for i, id := range ids {
				if affected[i] {
					want.SelectedTests = append(want.SelectedTests, id)
				} else {
					want.SkippedTests = append(want.SkippedTests, SkippedTest{TestID: id, Reason: SkipOutsideChange})
				}
			}
			want.SelectedTests = append(want.SelectedTests, "Unobserved")
			got, err := Select(in)
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("graph=%06b changed=%v: got %+v, err=%v, want %+v", graph, in.ChangedFiles, got, err, want)
			}
		}
	}
}

func TestSelectUncoveredChangeOverridesReachability(t *testing.T) {
	in := Input{
		ChangedFiles: []string{"measured.go", "unmeasured.go"},
		Tests:        []string{"Unrelated", "Importer", "Unobserved", "Direct"},
		Coverage:     map[string][]string{"measured.go": {"Direct"}, "importer.go": {"Importer"}, "other.go": {"Unrelated"}},
		Imports:      map[string][]string{"importer.go": {"unmeasured.go"}},
	}
	want := Result{
		SelectedTests:   []string{"Direct", "Importer", "Unobserved", "Unrelated"},
		SkippedTests:    []SkippedTest{},
		UncoveredFiles:  []string{"unmeasured.go"},
		FullSuite:       true,
		FullSuiteReason: RunAllUncoveredChange,
	}
	got, err := Select(in)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, err=%v, want %+v", got, err, want)
	}
}

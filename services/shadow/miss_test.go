package shadow

import (
	"reflect"
	"testing"
)

func TestComputeMisses(t *testing.T) {
	tests := []struct {
		name     string
		selected []string
		full     []TestResult
		want     []Miss
	}{
		{
			name:     "mixed outcomes preserve flaky and repeated failures",
			selected: []string{"keep", "keep", "pkg::test[1]"},
			full: []TestResult{
				{TestID: "keep", Outcome: Failed, Flaky: true},
				{TestID: "pass", Outcome: Passed, Flaky: true},
				{TestID: "skip", Outcome: Skipped},
				{TestID: "flaky", Outcome: Failed, Flaky: true},
				{TestID: "flaky", Outcome: Passed, Flaky: true},
				{TestID: "pkg::test[10]", Outcome: Failed},
				{TestID: "pkg::test[1]", Outcome: Failed},
				{TestID: "flaky", Outcome: Failed, Flaky: true},
			},
			want: []Miss{
				{TestID: "flaky", Flaky: true},
				{TestID: "pkg::test[10]"},
				{TestID: "flaky", Flaky: true},
			},
		},
		{
			name:     "explicitly empty selection counts all failures",
			selected: []string{},
			full: []TestResult{
				{TestID: "regular", Outcome: Failed},
				{TestID: "flaky", Outcome: Failed, Flaky: true},
			},
			want: []Miss{{TestID: "regular"}, {TestID: "flaky", Flaky: true}},
		},
		{
			name:     "full selection has no misses",
			selected: []string{"a", "b"},
			full: []TestResult{
				{TestID: "a", Outcome: Failed},
				{TestID: "b", Outcome: Failed, Flaky: true},
			},
			want: []Miss{},
		},
		{name: "explicitly empty report contributes no results", selected: []string{}, full: []TestResult{}, want: []Miss{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ComputeMisses(tt.selected, tt.full)
			if err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %#v (%v), want %#v", got, err, tt.want)
			}
		})
	}
}

func TestRejectsMalformedEvidenceWithoutPartialReport(t *testing.T) {
	for _, tt := range []struct {
		name     string
		selected []string
		result   TestResult
	}{
		{name: "empty selected ID", selected: []string{""}, result: TestResult{TestID: "x", Outcome: Failed}},
		{name: "empty result ID", selected: []string{}, result: TestResult{Outcome: Failed}},
		{name: "unknown result outcome", selected: []string{}, result: TestResult{TestID: "x", Outcome: "unknown"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ComputeMisses(tt.selected, []TestResult{{TestID: "valid-miss", Outcome: Failed}, tt.result})
			if err == nil || got != nil {
				t.Fatalf("got %#v (%v); want error and no partial report", got, err)
			}
		})
	}
}

func TestMissingEvidenceIsNotZeroMisses(t *testing.T) {
	for _, input := range []struct {
		selected []string
		full     []TestResult
	}{
		{nil, []TestResult{}},
		{[]string{}, nil},
	} {
		got, err := ComputeMisses(input.selected, input.full)
		if err == nil || got != nil {
			t.Fatalf("got %#v (%v); want missing-evidence error", got, err)
		}
	}
}

// Generate selection subsets and full-run vectors independently. Use linear
// membership in the oracle, not the production map implementation.
func FuzzComputeMisses(f *testing.F) {
	f.Add(byte(0), []byte{})
	f.Add(byte(0), []byte{2, 5, 2, 13, 31})
	f.Add(byte(3), []byte{1, 5, 7, 17, 22, 33, 1})
	f.Add(byte(255), []byte{1, 3, 7, 12, 38})
	f.Fuzz(func(t *testing.T, selectionMask byte, observations []byte) {
		ids := []string{"go/Test/table", "pytest::case[1]", "pytest::case[10]", "jest: path with spaces"}
		outcomes := []Outcome{Passed, Failed, Skipped}
		selected := []string{}
		for i, id := range ids {
			if selectionMask&(1<<i) != 0 {
				selected = append(selected, id)
			}
		}
		full := make([]TestResult, 0, len(observations))
		for _, b := range observations {
			full = append(full, TestResult{
				TestID:  ids[int(b>>3)%len(ids)],
				Outcome: outcomes[int(b)%len(outcomes)],
				Flaky:   b&4 != 0,
			})
		}
		want := make([]Miss, 0)
		for _, result := range full {
			if result.Outcome != Failed {
				continue
			}
			omitted := true
			for _, id := range selected {
				if result.TestID == id {
					omitted = false
					break
				}
			}
			if omitted {
				want = append(want, Miss{TestID: result.TestID, Flaky: result.Flaky})
			}
		}
		got, err := ComputeMisses(selected, full)
		if err != nil || len(got) != len(want) || !reflect.DeepEqual(got, want) {
			t.Fatalf("got %#v (%v), want %#v", got, err, want)
		}
	})
}

package wastecoverageversions

import "testing"

type occurrence struct {
	run, attempt int
	job, test    string
	ordinal      int
}

type timing struct {
	key     occurrence
	seconds int
}

// Each coverage export carries its own revision and maps occurrences to files.
type coverage struct {
	revision string
	files    map[occurrence]string
}

type tally struct{ count, seconds int }
type result struct{ measured, touchesChange, elsewhere, unknown tally }

func (t *tally) add(seconds int) {
	t.count++
	t.seconds += seconds
}

func classify(roster []timing, reviewed string, exports []coverage) (out result) {
	for _, observed := range roster {
		out.measured.add(observed.seconds)
		bucket := &out.unknown
		for _, export := range exports {
			if export.revision != reviewed {
				continue
			}
			file, ok := export.files[observed.key]
			if !ok {
				continue
			}
			if file == "kite.go" {
				bucket = &out.touchesChange
			} else {
				bucket = &out.elsewhere
			}
		}
		bucket.add(observed.seconds)
	}
	return out
}

func TestCoverageRevisionBinding(t *testing.T) {
	roster := []timing{
		{occurrence{41, 1, "unit", "Flight", 1}, 7},
		{occurrence{41, 1, "unit", "Flight", 2}, 11},
		{occurrence{41, 2, "unit", "Flight", 1}, 13},
		{occurrence{41, 1, "integration", "Flight", 1}, 17},
		{occurrence{42, 1, "unit", "Flight", 1}, 19},
		{occurrence{41, 1, "unit", "Landing", 1}, 23},
	}
	old := coverage{"atlas-1", map[occurrence]string{
		{41, 1, "unit", "Flight", 1}: "tail.go",
		{41, 1, "unit", "Flight", 2}: "kite.go",
		{41, 2, "unit", "Flight", 1}: "kite.go",
	}}
	current := coverage{"atlas-2", map[occurrence]string{
		{41, 1, "unit", "Flight", 1}: "kite.go",
		{41, 1, "unit", "Flight", 2}: "tail.go",
	}}
	for _, tc := range []struct {
		name, reviewed string
		exports        []coverage
		want           result
	}{
		{"formerly_valid", "atlas-1", []coverage{old}, result{tally{6, 90}, tally{2, 24}, tally{1, 7}, tally{3, 59}}},
		{"stale_only", "atlas-2", []coverage{old}, result{tally{6, 90}, tally{}, tally{}, tally{6, 90}}},
		{"current_with_stale", "atlas-2", []coverage{current, old}, result{tally{6, 90}, tally{1, 7}, tally{1, 11}, tally{4, 72}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := classify(roster, tc.reviewed, tc.exports); got != tc.want {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

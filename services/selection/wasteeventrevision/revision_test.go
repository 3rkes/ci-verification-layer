package wasteeventrevision_test

import (
	"reflect"
	"testing"
)

type execution struct{ run, test string }
type observation struct {
	id      execution
	seconds int
}
type revision struct {
	id      execution
	version int
	class   string
}
type line struct {
	observation
	class string
}

// Each capture owns its rows. Only an observation can supply time or create a row.
func capture(roster [2]observation, history []revision, asOf int) []line {
	var rows []line
	for _, obs := range roster {
		row := line{obs, "unknown"}
		latest := 0
		for _, change := range history {
			if change.id == obs.id && change.version <= asOf && change.version > latest {
				row.class = change.class
				latest = change.version
			}
		}
		rows = append(rows, row)
	}
	return rows
}

func TestClassificationCorrectionPreservesObservedTime(t *testing.T) {
	alpha := execution{"fictional-run", "alpha"}
	beta := execution{"fictional-run", "beta"}
	roster := [2]observation{{alpha, 17}, {beta, 9}}
	history := []revision{
		{alpha, 2, "unrelated"},
		{execution{"foreign-run", "beta"}, 2, "unrelated"},
		{execution{"fictional-run", "absent"}, 2, "unrelated"},
		{alpha, 1, "related"},
		{beta, 1, "related"},
	}
	first := capture(roster, history, 1)
	second := capture(roster, history, 2)
	for _, tc := range []struct {
		name      string
		got, want []line
	}{
		{"original", first, []line{{observation{alpha, 17}, "related"}, {observation{beta, 9}, "related"}}},
		{"corrected", second, []line{{observation{alpha, 17}, "unrelated"}, {observation{beta, 9}, "related"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !reflect.DeepEqual(tc.got, tc.want) {
				t.Fatalf("rows = %+v, want %+v", tc.got, tc.want)
			}
		})
	}
}

package wastesupportemits

import (
	"reflect"
	"testing"
)

type observation struct {
	producer, runner, coveredPath string
	seconds                       int
}

type result struct {
	observation
	class, unavailable string
}

type report struct {
	rows                                                               []result
	observedSeconds, supportedRows, supportedSeconds, unrelatedSeconds int
}

// Each known-runner row carries complete, single-file coverage in this fixture.
func summarize(roster []observation, changedPath string) report {
	var r report
	for _, obs := range roster {
		row := result{observation: obs}
		r.observedSeconds += obs.seconds
		if obs.runner != "go test" {
			row.unavailable = "unsupported_producer"
		} else {
			r.supportedRows++
			r.supportedSeconds += obs.seconds
			row.class = "related"
			if obs.coveredPath != changedPath {
				row.class = "unrelated"
				r.unrelatedSeconds += obs.seconds
			}
		}
		r.rows = append(r.rows, row)
	}
	return r
}

func TestSupportedSubset(t *testing.T) {
	goRow := observation{"fern", "go test", "fern.go", 12}
	other := observation{"mica", "fictional-runner", "mica.zz", 18}
	for _, tc := range []struct {
		name, changed string
		roster        []observation
		want          report
	}{
		{"mixed", "leaf.go", []observation{other, goRow}, report{
			rows:            []result{{other, "", "unsupported_producer"}, {goRow, "unrelated", ""}},
			observedSeconds: 30, supportedRows: 1, supportedSeconds: 12, unrelatedSeconds: 12,
		}},
		{"supported_positive_control", "fern.go", []observation{goRow}, report{
			rows: []result{{goRow, "related", ""}}, observedSeconds: 12,
			supportedRows: 1, supportedSeconds: 12, unrelatedSeconds: 0,
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := summarize(tc.roster, tc.changed)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

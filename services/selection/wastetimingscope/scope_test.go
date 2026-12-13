package wastetimingscope

import (
	"reflect"
	"testing"
)

// All identifiers and ticks (seconds) are synthetic.
type execution struct {
	repo, run, attempt, job string
}

type interval struct{ start, end int }

type observation struct {
	name string
	key  execution
	span interval
}

type attribution struct {
	measured map[string]int
	unknown  map[string]string
	work     int
}

func attribute(key execution, wall interval, observations []observation) attribution {
	result := attribution{measured: map[string]int{}, unknown: map[string]string{}}
	for _, obs := range observations {
		switch {
		case obs.key != key:
			result.unknown[obs.name] = "execution mismatch"
		case obs.span.start < wall.start || obs.span.start >= wall.end ||
			obs.span.end < obs.span.start || obs.span.end > wall.end:
			result.unknown[obs.name] = "outside job wall or reversed"
		default:
			duration := obs.span.end - obs.span.start
			result.measured[obs.name] = duration
			result.work += duration
		}
	}
	return result
}

func TestExactJobTimingScope(t *testing.T) {
	job := execution{"fixture/repo", "run-7", "2", "job-3"}
	wall := interval{100, 110}
	reportJob := execution{"fixture/repo", "run-7", "2", "job-3"}
	otherJob := execution{"fixture/repo", "run-7", "2", "job-4"}
	observations := []observation{
		{"first", reportJob, interval{100, 108}},
		{"overlap", reportJob, interval{104, 110}},
		{"zero", reportJob, interval{109, 109}},
		{"crosses-end", reportJob, interval{108, 111}},
		{"at-end", reportJob, interval{110, 110}},
		{"different-job", otherJob, interval{102, 105}},
		{"unbound", execution{}, interval{102, 105}},
	}
	got := attribute(job, wall, observations)
	want := attribution{
		measured: map[string]int{"first": 8, "overlap": 6, "zero": 0},
		unknown: map[string]string{
			"crosses-end":   "outside job wall or reversed",
			"at-end":        "outside job wall or reversed",
			"different-job": "execution mismatch",
			"unbound":       "execution mismatch",
		},
		work: 14,
	}
	if !reflect.DeepEqual(got, want) || wall.end-wall.start != 10 {
		t.Fatalf("wall=%d seconds, attribution=%+v; want 10 seconds and %+v", wall.end-wall.start, got, want)
	}
}

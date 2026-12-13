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

type occurrence struct {
	job  execution
	name string
}

type attribution struct {
	measured map[occurrence]int
	unknown  map[occurrence]string
	work     int
}

func attribute(key execution, wall interval, observations []observation) attribution {
	result := attribution{measured: map[occurrence]int{}, unknown: map[occurrence]string{}}
	spans := make(map[occurrence]interval)
	for _, obs := range observations {
		id := occurrence{obs.key, obs.name}
		if previous, seen := spans[id]; seen && previous != obs.span {
			result.unknown[id] = "conflicting intervals"
		}
		spans[id] = obs.span
	}
	for id, span := range spans {
		switch {
		case id.job != key:
			result.unknown[id] = "execution mismatch"
		case result.unknown[id] != "":
			continue
		case span.start < wall.start || span.start >= wall.end ||
			span.end < span.start || span.end > wall.end:
			result.unknown[id] = "outside job wall or reversed"
		default:
			duration := span.end - span.start
			result.measured[id] = duration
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
		measured: map[occurrence]int{{job, "first"}: 8, {job, "overlap"}: 6, {job, "zero"}: 0},
		unknown: map[occurrence]string{
			{job, "crosses-end"}:        "outside job wall or reversed",
			{job, "at-end"}:             "outside job wall or reversed",
			{otherJob, "different-job"}: "execution mismatch",
			{execution{}, "unbound"}:    "execution mismatch",
		},
		work: 14,
	}
	if !reflect.DeepEqual(got, want) || wall.end-wall.start != 10 {
		t.Fatalf("wall=%d seconds, attribution=%+v; want 10 seconds and %+v", wall.end-wall.start, got, want)
	}
}

func TestReconcileExactOccurrence(t *testing.T) {
	job := execution{"fixture/repo", "run-7", "2", "job-3"}
	other := execution{"fixture/repo", "run-7", "2", "job-4"}
	wall := interval{100, 110}
	first, second := interval{101, 104}, interval{105, 108}
	for _, tc := range []struct {
		name       string
		deliveries []interval
		conflict   bool
		work       int
	}{
		{"conflict_forward", []interval{first, second, first}, true, 5},
		{"conflict_reverse", []interval{second, first, second}, true, 5},
		{"identical_redelivery", []interval{first, first}, false, 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			observations := []observation{
				{"sibling", job, interval{100, 105}},
				{"zero", job, interval{109, 109}},
				{"target", other, interval{102, 106}},
			}
			for _, span := range tc.deliveries {
				observations = append(observations, observation{"target", job, span})
			}
			want := attribution{
				measured: map[occurrence]int{{job, "sibling"}: 5, {job, "zero"}: 0},
				unknown:  map[occurrence]string{{other, "target"}: "execution mismatch"},
				work:     tc.work,
			}
			target := occurrence{job, "target"}
			if tc.conflict {
				want.unknown[target] = "conflicting intervals"
			} else {
				want.measured[target] = 3
			}
			if got := attribute(job, wall, observations); !reflect.DeepEqual(got, want) {
				t.Fatalf("got %+v, want %+v", got, want)
			}
		})
	}
}

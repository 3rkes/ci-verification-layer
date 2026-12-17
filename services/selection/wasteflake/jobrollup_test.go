package wasteflake

import (
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestRollupJobs(t *testing.T) {
	ms := func(n int64) *int64 { return &n }
	a := JobSummary{JobScope{"repo", "head", "run", "attempt", "a"}, SubtotalMeasured, ms(7), false}
	b, replay, eight, zero, max, partial, missing, overflow := a, a, a, a, a, a, a, a
	b.Scope.JobID = "b"
	replay.KnownFlakyMS = ms(7)
	eight.KnownFlakyMS = ms(8)
	zero.KnownFlakyMS = ms(0)
	max.KnownFlakyMS = ms(math.MaxInt64)
	partial.Incomplete = true
	missing.Status, missing.KnownFlakyMS = SubtotalUnavailable, nil
	overflow.Status, overflow.KnownFlakyMS = SubtotalOverflow, nil
	both := JobRollup{Jobs: 2, Measured: 2, Status: SubtotalMeasured, KnownFlakyMS: ms(14)}
	quarantine := JobRollup{Jobs: 2, Conflicts: 1, Measured: 1, Status: SubtotalMeasured, KnownFlakyMS: ms(7), SubmittedIncomplete: true}
	for _, tc := range []struct {
		name string
		in   []JobSummary
		want JobRollup
	}{
		{"distinct_jobs", []JobSummary{a, b}, both},
		{"replay", []JobSummary{a, b, replay}, both},
		{"sticky_conflict", []JobSummary{a, eight, replay, b}, quarantine},
		{"completeness_conflict", []JobSummary{a, partial, b}, quarantine},
		{"status_conflict", []JobSummary{missing, overflow, b}, quarantine},
		{"resolve_before_sum", []JobSummary{max, b, a}, quarantine},
		{"empty", nil, JobRollup{Status: SubtotalUnavailable, SubmittedIncomplete: true}},
		{"zero", []JobSummary{zero}, JobRollup{Jobs: 1, Measured: 1, Status: SubtotalMeasured, KnownFlakyMS: ms(0)}},
		{"partial", []JobSummary{partial}, JobRollup{Jobs: 1, Measured: 1, Status: SubtotalMeasured, KnownFlakyMS: ms(7), SubmittedIncomplete: true}},
		{"unavailable", []JobSummary{missing}, JobRollup{Jobs: 1, Unavailable: 1, Status: SubtotalUnavailable, SubmittedIncomplete: true}},
		{"input_overflow", []JobSummary{overflow, b}, JobRollup{Jobs: 2, InputOverflows: 1, Measured: 1, Status: SubtotalMeasured, KnownFlakyMS: ms(7), SubmittedIncomplete: true}},
		{"sum_overflow", []JobSummary{max, b}, JobRollup{Jobs: 2, Measured: 2, Status: SubtotalOverflow, SubmittedIncomplete: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for range 2 {
				before := slices.Clone(tc.in)
				for i, s := range before {
					if s.KnownFlakyMS != nil {
						before[i].KnownFlakyMS = ms(*s.KnownFlakyMS)
					}
				}
				got, err := RollupJobs(tc.in)
				if err != nil || !reflect.DeepEqual(got, tc.want) {
					t.Fatal("unexpected rollup")
				}
				if !reflect.DeepEqual(before, tc.in) {
					t.Fatal("input mutated")
				}
				slices.Reverse(tc.in)
			}
		})
	}
}

func TestRollupJobsRejectsInvalid(t *testing.T) {
	n := int64(7)
	a := JobSummary{JobScope{"private-repo", "private-head", "private-run", "private-attempt", "private-job"}, SubtotalMeasured, &n, false}
	for name, change := range map[string]func(*JobSummary){
		"repo":              func(s *JobSummary) { s.Scope.Repo = "private-other" },
		"head":              func(s *JobSummary) { s.Scope.HeadSHA = "private-other" },
		"run":               func(s *JobSummary) { s.Scope.RunID = "private-other" },
		"attempt":           func(s *JobSummary) { s.Scope.RunAttemptID = "private-other" },
		"blank_job":         func(s *JobSummary) { s.Scope.JobID = " " },
		"nil_measured":      func(s *JobSummary) { s.KnownFlakyMS = nil },
		"negative":          func(s *JobSummary) { v := int64(-1); s.KnownFlakyMS = &v },
		"unavailable_value": func(s *JobSummary) { s.Status = SubtotalUnavailable },
		"overflow_value":    func(s *JobSummary) { s.Status = SubtotalOverflow },
		"unknown":           func(s *JobSummary) { s.Status = "private-status" },
	} {
		t.Run(name, func(t *testing.T) {
			b := a
			change(&b)
			got, err := RollupJobs([]JobSummary{a, b})
			if err == nil || strings.Contains(err.Error(), "private") || got != (JobRollup{}) {
				t.Fatal("expected redacted rejection without partial result")
			}
		})
	}
}

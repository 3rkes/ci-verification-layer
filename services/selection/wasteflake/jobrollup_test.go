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

func rosterJob(id string, ms int64) JobSummary {
	return JobSummary{JobScope{"private-repo", "private-head", "private-run", "private-attempt", "private-" + id}, SubtotalMeasured, &ms, false}
}

func TestRollupJobsWithRosterEvidence(t *testing.T) {
	a, b, c := rosterJob("a", 7), rosterJob("b", 0), rosterJob("c", 9)
	expected := []JobScope{a.Scope, b.Scope}
	partial, unavailable, overflow := b, b, b
	partial.Incomplete = true
	unavailable.Status, unavailable.KnownFlakyMS = SubtotalUnavailable, nil
	overflow.Status, overflow.KnownFlakyMS = SubtotalOverflow, nil
	ms := func(n int64) *int64 { return &n }
	for _, tc := range []struct {
		name                           string
		input                          []JobSummary
		roster                         []JobScope
		submitted, matched             *int64
		status                         SubtotalStatus
		missing, unexpected, conflicts int
		supported                      bool
	}{
		{"missing_and_unexpected", []JobSummary{a, a, c}, expected, ms(16), ms(7), SubtotalMeasured, 1, 1, 0, false},
		{"measured_zero", []JobSummary{a, a, b}, expected, ms(7), ms(7), SubtotalMeasured, 0, 0, 0, true},
		{"conflict_replay", []JobSummary{a, b, rosterJob("b", 9), b}, expected, ms(7), ms(7), SubtotalMeasured, 0, 0, 1, false},
		{"unknown_roster", []JobSummary{a}, nil, ms(7), nil, SubtotalUnavailable, 0, 0, 0, false},
		{"empty_roster", []JobSummary{a, a}, []JobScope{}, ms(7), nil, SubtotalUnavailable, 0, 1, 0, false},
		{"nothing_expected", nil, []JobScope{}, nil, nil, SubtotalUnavailable, 0, 0, 0, false},
		{"no_submissions", nil, expected, nil, nil, SubtotalUnavailable, 2, 0, 0, false},
		{"partial", []JobSummary{a, partial}, expected, ms(7), ms(7), SubtotalMeasured, 0, 0, 0, false},
		{"unavailable", []JobSummary{a, unavailable}, expected, ms(7), ms(7), SubtotalMeasured, 0, 0, 0, false},
		{"input_overflow", []JobSummary{a, overflow}, expected, ms(7), ms(7), SubtotalMeasured, 0, 0, 0, false},
		{"sum_overflow", []JobSummary{a, rosterJob("b", math.MaxInt64)}, expected, nil, nil, SubtotalOverflow, 0, 0, 0, false},
		{"unexpected_overflow", []JobSummary{a, b, rosterJob("c", math.MaxInt64)}, expected, nil, ms(7), SubtotalMeasured, 0, 1, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var first RosterRollup
			for order := range 4 {
				input, roster := slices.Clone(tc.input), slices.Clone(tc.roster)
				if order&1 != 0 {
					slices.Reverse(input)
				}
				if order&2 != 0 {
					slices.Reverse(roster)
				}
				before, scopes := slices.Clone(input), slices.Clone(roster)
				for i, s := range before {
					if s.KnownFlakyMS != nil {
						before[i].KnownFlakyMS = ms(*s.KnownFlakyMS)
					}
				}
				got, err := RollupJobsWithRoster(input, roster)
				if err != nil || !reflect.DeepEqual(before, input) || !reflect.DeepEqual(scopes, roster) {
					t.Fatal("unexpected error or mutation")
				}
				legacy, err := RollupJobs(input)
				if err != nil || !reflect.DeepEqual(got.Submitted, legacy) || !reflect.DeepEqual(got.Submitted.KnownFlakyMS, tc.submitted) {
					t.Fatal("submitted rollup changed")
				}
				if got.RosterAvailable != (roster != nil) || got.Missing != tc.missing || got.Unexpected != tc.unexpected ||
					got.ExpectedTotalSupported != tc.supported || got.Matched.Status != tc.status ||
					got.Matched.Jobs != len(roster)-tc.missing || got.Matched.Conflicts != tc.conflicts ||
					!reflect.DeepEqual(got.Matched.KnownFlakyMS, tc.matched) {
					t.Fatalf("unexpected evidence %+v", got)
				}
				if order == 0 {
					first = got
				} else if !reflect.DeepEqual(got, first) {
					t.Fatal("order changed result")
				}
			}
		})
	}
}

func TestRollupJobsWithRosterAtomicErrors(t *testing.T) {
	a, b := rosterJob("a", 7), rosterJob("b", 0)
	other, blank, bad := b, b, b
	other.Scope.RunAttemptID = "private-other"
	blank.Scope.JobID = " "
	bad.KnownFlakyMS = nil
	for _, tc := range []struct {
		name   string
		input  []JobSummary
		roster []JobScope
	}{
		{"duplicate", []JobSummary{a}, []JobScope{a.Scope, a.Scope}},
		{"blank", []JobSummary{a}, []JobScope{a.Scope, blank.Scope}},
		{"mixed_roster", nil, []JobScope{a.Scope, other.Scope}},
		{"mixed_input", []JobSummary{a, other}, nil},
		{"across_batches", []JobSummary{other}, []JobScope{a.Scope}},
		{"invalid_unexpected", []JobSummary{a, bad}, []JobScope{a.Scope}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := RollupJobsWithRoster(tc.input, tc.roster)
			if err == nil || strings.Contains(err.Error(), "private") || got != (RosterRollup{}) {
				t.Fatal("expected atomic identifier-free rejection")
			}
		})
	}
}

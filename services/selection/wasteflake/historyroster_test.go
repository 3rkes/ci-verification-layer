package wasteflake

import (
	"math"
	"reflect"
	"slices"
	"testing"
)

func rosterJob1228(attempt, job string, ms int64) JobSummary {
	return JobSummary{Scope: JobScope{"repo", "head", "run", attempt, job}, Status: SubtotalMeasured, KnownFlakyMS: &ms}
}

func TestHistoryRoster1228MissingAttempt(t *testing.T) {
	first := rosterJob1228("1", "a", 0)
	second := rosterJob1228("2", "a", 7)
	other := rosterJob1228("2", "b", 8)
	expected := []JobScope{second.Scope, first.Scope, other.Scope}
	rerun := rosterJob1228("3", "a", 9)
	for _, extra := range []int{0, 1} {
		input := []JobSummary{first, first}
		if extra == 1 {
			input = append(input, rerun, rerun)
		}
		before, roster := slices.Clone(input), slices.Clone(expected)
		got, err := RollupHistoryWithRoster("repo", input, expected)
		if err != nil || got.MissingAttempts != 1 || got.MissingJobs != 2 ||
			got.UnexpectedAttempts != extra || got.UnexpectedJobs != extra || got.ExpectedTotalSupported ||
			got.Submitted.Attempts != 1+extra || got.Matched.Jobs != 1 || got.Matched.KnownFlakyMS == nil || *got.Matched.KnownFlakyMS != 0 {
			t.Fatalf("missing attempt: %+v, %v", got, err)
		}
		if !slices.Equal(before, input) || !slices.Equal(roster, expected) {
			t.Fatal("input reordered")
		}
		slices.Reverse(input)
		slices.Reverse(expected)
		again, err := RollupHistoryWithRoster("repo", input, expected)
		if err != nil || !reflect.DeepEqual(got, again) {
			t.Fatal("order dependent result")
		}
	}
	wrong := rosterJob1228("2", "c", 1)
	got, err := RollupHistoryWithRoster("repo", []JobSummary{first, wrong}, expected)
	if err != nil || got.MissingAttempts != 0 || got.UnexpectedAttempts != 0 || got.MissingJobs != 2 || got.UnexpectedJobs != 1 || got.ExpectedTotalSupported {
		t.Fatalf("wrong job: %+v, %v", got, err)
	}
}

func TestHistoryRoster1228Evidence(t *testing.T) {
	a, b := rosterJob1228("1", "a", 0), rosterJob1228("2", "a", 0)
	expected := []JobScope{a.Scope, b.Scope}
	check := func(input []JobSummary, supported bool, status SubtotalStatus) HistoryRollup {
		t.Helper()
		got, err := RollupHistoryWithRoster("repo", input, expected)
		if err != nil || !got.RosterAvailable || got.ExpectedTotalSupported != supported || got.Matched.Status != status || got.MissingJobs != 0 || got.MissingAttempts != 0 || got.UnexpectedJobs != 0 || got.UnexpectedAttempts != 0 || !reflect.DeepEqual(got.Submitted, got.Matched) {
			t.Fatalf("evidence: %+v, %v", got, err)
		}
		return got.Matched
	}
	zero := check([]JobSummary{a, b, a}, true, SubtotalMeasured)
	if zero.KnownFlakyMS == nil || *zero.KnownFlakyMS != 0 {
		t.Fatal("lost measured zero")
	}
	big := rosterJob1228("1", "a", math.MaxInt64)
	one := rosterJob1228("2", "a", 1)
	overflow := check([]JobSummary{big, one}, false, SubtotalOverflow)
	if overflow.KnownFlakyMS != nil || overflow.OverflowedAttempts != 0 {
		t.Fatal("incorrect history overflow")
	}
	conflict := check([]JobSummary{big, one, a, big}, false, SubtotalMeasured)
	if conflict.Conflicts != 1 || conflict.KnownFlakyMS == nil || *conflict.KnownFlakyMS != 1 {
		t.Fatal("conflict contributed time")
	}
	a.Incomplete = true
	check([]JobSummary{a, b}, false, SubtotalMeasured)
}

func TestHistoryRoster1228Inventory(t *testing.T) {
	a := rosterJob1228("1", "a", 1)
	for _, expected := range [][]JobScope{nil, {}} {
		got, err := RollupHistoryWithRoster("repo", []JobSummary{a}, expected)
		want := 0
		if expected != nil {
			want = 1
		}
		if err != nil || got.RosterAvailable != (expected != nil) || got.UnexpectedJobs != want || got.UnexpectedAttempts != want || got.Matched.Status != SubtotalUnavailable || got.ExpectedTotalSupported {
			t.Fatalf("inventory: %+v, %v", got, err)
		}
	}
	foreign := a.Scope
	foreign.Repo = "other"
	for _, bad := range []JobScope{a.Scope, foreign, {}} {
		got, err := RollupHistoryWithRoster("repo", []JobSummary{a}, []JobScope{a.Scope, bad})
		if err == nil || got != (HistoryRosterRollup{}) {
			t.Fatal("invalid roster returned partial evidence")
		}
	}
	invalid := rosterJob1228("3", "a", -1)
	got, err := RollupHistoryWithRoster("repo", []JobSummary{a, invalid}, []JobScope{a.Scope})
	if err == nil || got != (HistoryRosterRollup{}) {
		t.Fatal("invalid unexpected submission accepted")
	}
}

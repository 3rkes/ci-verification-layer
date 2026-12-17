package wasteflake

import (
	"math"
	"reflect"
	"slices"
	"testing"
)

func TestDiagnoseJobConflicts1229(t *testing.T) {
	ms := func(n int64) *int64 { return &n }
	job := func(id string) JobScope { return JobScope{"repo", "head", "run", "attempt", id} }
	mixed := []JobSummary{
		{job("mixed"), SubtotalUnavailable, nil, true},
		{job("mixed"), SubtotalMeasured, ms(math.MaxInt64), false},
		{job("mixed"), SubtotalMeasured, ms(0), false},
	}
	clean := JobSummary{job("clean"), SubtotalMeasured, ms(7), false}
	partial := JobSummary{job("partial"), SubtotalMeasured, ms(3), true}
	for _, order := range [][3]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}} {
		input := []JobSummary{clean, mixed[order[0]], mixed[order[1]], mixed[order[2]], mixed[order[0]],
			{job("clean"), SubtotalMeasured, ms(7), false}, partial,
			{job("partial"), SubtotalMeasured, ms(3), false}}
		before := slices.Clone(input)
		snapshot := slices.Clone(input)
		for i, s := range snapshot {
			if s.KnownFlakyMS != nil {
				snapshot[i].KnownFlakyMS = ms(*s.KnownFlakyMS)
			}
		}
		rollup, err := RollupJobs(input)
		if err != nil {
			t.Fatal(err)
		}
		got, err := DiagnoseJobConflicts(input)
		want := JobConflictReport{Rollup: rollup, Status: 1, DurationMS: 1, Incomplete: 2}
		if err != nil || !reflect.DeepEqual(got, want) || rollup.Conflicts != 2 || rollup.Measured != 1 || rollup.Status != SubtotalMeasured || *rollup.KnownFlakyMS != 7 {
			t.Fatalf("order %v: got %+v, %v, want %+v", order, got, err, want)
		}
		if !slices.Equal(before, input) || !reflect.DeepEqual(snapshot, input) {
			t.Fatal("input changed")
		}
	}
}

func TestDiagnoseJobConflicts1229StatusOnly(t *testing.T) {
	scope := JobScope{"repo", "head", "run", "attempt", "job"}
	got, err := DiagnoseJobConflicts([]JobSummary{{scope, SubtotalUnavailable, nil, false}, {scope, SubtotalOverflow, nil, false}})
	if err != nil || got.Rollup.Conflicts != 1 || got.Status != 1 || got.DurationMS != 0 || got.Incomplete != 0 {
		t.Fatalf("%+v, %v", got, err)
	}
}

func TestDiagnoseJobConflicts1229LateInvalid(t *testing.T) {
	scope := JobScope{"private-repo", "private-head", "private-run", "private-attempt", "private-job"}
	n := int64(7)
	input := []JobSummary{{scope, SubtotalMeasured, &n, false}, {scope, SubtotalUnavailable, nil, true}, {scope, SubtotalMeasured, nil, false}}
	got, err := DiagnoseJobConflicts(input)
	if err == nil || err.Error() != "invalid job summary or mismatched run attempt" || got != (JobConflictReport{}) {
		t.Fatalf("%+v, %v", got, err)
	}
}

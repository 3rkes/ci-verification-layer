package wasteoverlap

import (
	"reflect"
	"slices"
	"testing"
)

func TestSummarizeWithGaps(t *testing.T) {
	rows := []Interval{
		{StartMS: ms(0)}, {StartMS: ms(2)}, {EndMS: ms(5)},
		{}, {}, {}, {StartMS: ms(0), EndMS: ms(5)},
	}
	wall := ms(10)
	want, err := Summarize(rows, wall)
	if err != nil {
		t.Fatal(err)
	}
	wantGaps := EndpointGaps{MissingStartOnly: 1, MissingEndOnly: 2, MissingBoth: 3}
	for _, name := range []string{"mixed", "reordered"} {
		t.Run(name, func(t *testing.T) {
			report, gaps, err := SummarizeWithGaps(rows, wall)
			if err != nil || !reflect.DeepEqual(report, want) || gaps != wantGaps {
				t.Fatalf("report %+v, gaps %+v, error %v", report, gaps, err)
			}
			if gaps.MissingStartOnly+gaps.MissingEndOnly+gaps.MissingBoth != report.Unassigned {
				t.Fatalf("gaps %+v do not account for %d unassigned", gaps, report.Unassigned)
			}
			if report.KnownOccupiedSeconds == nil || *report.KnownOccupiedSeconds != 0.005 {
				t.Fatal("expected 5 ms occupied")
			}
		})
		slices.Reverse(rows)
	}
}

func TestSummarizeWithGapsInvalidOffsets(t *testing.T) {
	for name, invalid := range map[string]Interval{
		"negativeStart": {StartMS: ms(-1)},
		"negativeEnd":   {EndMS: ms(-1)},
		"reversed":      {StartMS: ms(5), EndMS: ms(1)},
	} {
		t.Run(name, func(t *testing.T) {
			rows := []Interval{{}, {ms(0), ms(5)}, invalid}
			_, wantErr := Summarize(rows, ms(10))
			report, gaps, err := SummarizeWithGaps(rows, ms(10))
			if err == nil || wantErr == nil || err.Error() != wantErr.Error() ||
				report != (Report{}) || gaps != (EndpointGaps{}) {
				t.Fatalf("report %+v, gaps %+v, error %v, want zero values and %v", report, gaps, err, wantErr)
			}
		})
	}
}

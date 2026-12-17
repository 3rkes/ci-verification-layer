package wasteoverlap

import (
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestFlakyCoactivityPartition(t *testing.T) {
	const hi = math.MaxInt64 - 5
	for _, tc := range []struct {
		name   string
		rows   []Interval
		labels []string
		want   FlakyCoactivity
	}{
		{"overlap", []Interval{{ms(0), ms(8)}, {ms(4), ms(12)}, {ms(10), ms(14)}}, []string{"flaky", "flaky", "non_flaky"}, FlakyCoactivity{10, 2, 2}},
		{"touching", []Interval{{ms(0), ms(2)}, {ms(2), ms(5)}}, []string{"flaky", "non_flaky"}, FlakyCoactivity{2, 3, 0}},
		{"nested_and_empty", []Interval{{ms(1), ms(9)}, {ms(2), ms(6)}, {ms(3), ms(3)}}, []string{"non_flaky", "flaky", "non_flaky"}, FlakyCoactivity{0, 4, 4}},
		{"coincident_above_2_to_53", []Interval{{ms(hi), ms(hi + 2)}, {ms(hi + 2), ms(hi + 4)}, {ms(hi + 2), ms(hi + 5)}}, []string{"flaky", "flaky", "non_flaky"}, FlakyCoactivity{2, 1, 2}},
		{"empty", nil, nil, FlakyCoactivity{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bounds, err := SummarizeFlakyCoactivityBounds(tc.rows, tc.labels)
			if err != nil || bounds.FlakyOnlyLowerMS != tc.want.FlakyOnlyMS || bounds.FlakyOnlyUpperMS != tc.want.FlakyOnlyMS {
				t.Fatalf("classified bounds %+v, %v; want %d", bounds, err, tc.want.FlakyOnlyMS)
			}
			got, err := SummarizeFlakyCoactivity(tc.rows, tc.labels)
			if err != nil || got != tc.want {
				t.Fatalf("got %+v, %v; want %+v", got, err, tc.want)
			}
		})
	}
}

func TestFlakyCoactivityOrderAndUnchangedInputs(t *testing.T) {
	rows := []Interval{{ms(5), ms(8)}, {ms(1), ms(7)}, {ms(2), ms(4)}}
	labels := []string{"flaky", "non_flaky", "flaky"}
	for range 2 {
		before := make([]Interval, len(rows))
		for i, r := range rows {
			before[i] = Interval{ms(*r.StartMS), ms(*r.EndMS)}
		}
		classes := slices.Clone(labels)
		got, err := SummarizeFlakyCoactivity(rows, labels)
		if err != nil || got != (FlakyCoactivity{1, 2, 4}) {
			t.Fatalf("got %+v, %v", got, err)
		}
		if !reflect.DeepEqual(rows, before) || !slices.Equal(labels, classes) {
			t.Fatal("inputs changed")
		}
		slices.Reverse(rows)
		slices.Reverse(labels)
	}
}

func TestFlakyCoactivityRejectsInvalidRows(t *testing.T) {
	for _, tc := range []struct {
		name   string
		row    Interval
		labels []string
	}{
		{"missing_start", Interval{nil, ms(3)}, []string{"flaky"}},
		{"missing_end", Interval{ms(3), nil}, []string{"non_flaky"}},
		{"negative_start", Interval{ms(-1), ms(2)}, []string{"flaky"}},
		{"negative_end", Interval{ms(0), ms(-1)}, []string{"flaky"}},
		{"reversed", Interval{ms(3), ms(2)}, []string{"non_flaky"}},
		{"unsupported", Interval{ms(3), ms(3)}, []string{"private-marker"}},
		{"missing_label", Interval{ms(1), ms(2)}, nil},
		{"extra_label", Interval{ms(1), ms(2)}, []string{"flaky", "flaky"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows := []Interval{{ms(0), ms(5)}, tc.row}
			labels := append([]string{"flaky"}, tc.labels...)
			bounds, err := SummarizeFlakyCoactivityBounds(rows, labels)
			if err == nil || bounds != (FlakyCoactivityBounds{}) || strings.Contains(err.Error(), "private-marker") {
				t.Fatalf("bounds %+v, %v", bounds, err)
			}
			got, err := SummarizeFlakyCoactivity(rows, labels)
			if err == nil || got != (FlakyCoactivity{}) || strings.Contains(err.Error(), "private-marker") {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
}

func TestFlakyCoactivityTickOracle(t *testing.T) {
	var spans []Interval
	for a := int64(0); a <= 4; a++ {
		for b := a; b <= 4; b++ {
			spans = append(spans, Interval{ms(a), ms(b)})
		}
	}
	for _, x := range spans {
		for _, y := range spans {
			for _, z := range spans {
				rows := []Interval{x, y, z}
				var want FlakyCoactivity
				for tick := int64(0); tick < 4; tick++ {
					active := func(r Interval) bool { return *r.StartMS <= tick && tick < *r.EndMS }
					f, n := active(x) || active(y), active(z)
					if f && n {
						want.BothMS++
					} else if f {
						want.FlakyOnlyMS++
					} else if n {
						want.NonFlakyOnlyMS++
					}
				}
				got, err := SummarizeFlakyCoactivity(rows, []string{"flaky", "flaky", "non_flaky"})
				if err != nil || got != want {
					t.Fatalf("[%d,%d) [%d,%d) [%d,%d): got %+v, %v; want %+v", *x.StartMS, *x.EndMS, *y.StartMS, *y.EndMS, *z.StartMS, *z.EndMS, got, err, want)
				}
			}
		}
	}
}

func TestFlakyCoactivityBoundsPairedOrderAndInputs(t *testing.T) {
	rows := []Interval{{ms(0), ms(6)}, {ms(3), ms(9)}, {ms(7), ms(10)}}
	labels := []string{"flaky", "unknown", "non_flaky"}
	for range 2 {
		before := make([]Interval, len(rows))
		for i, r := range rows {
			before[i] = Interval{ms(*r.StartMS), ms(*r.EndMS)}
		}
		classes := slices.Clone(labels)
		got, err := SummarizeFlakyCoactivityBounds(rows, labels)
		if err != nil || !reflect.DeepEqual(got, FlakyCoactivityBounds{ms(10), 3, 7}) {
			t.Fatalf("got %+v, %v; want occupied 10 and bounds [3,7]", got, err)
		}
		if !reflect.DeepEqual(rows, before) || !slices.Equal(labels, classes) {
			t.Fatal("inputs changed")
		}
		slices.Reverse(rows)
		slices.Reverse(labels)
	}
}

func TestFlakyCoactivityBoundsUnknownUnion(t *testing.T) {
	for _, tc := range []struct {
		name   string
		rows   []Interval
		labels []string
		want   FlakyCoactivityBounds
	}{
		{"overlapping_unknowns", []Interval{{ms(0), ms(10)}, {ms(1), ms(5)}, {ms(3), ms(8)}}, []string{"flaky", "unknown", "unknown"}, FlakyCoactivityBounds{ms(10), 3, 10}},
		{"all_unknown_with_gap", []Interval{{ms(1), ms(5)}, {ms(3), ms(6)}, {ms(8), ms(10)}}, []string{"unknown", "unknown", "unknown"}, FlakyCoactivityBounds{ms(7), 0, 7}},
		{"touching_and_zero", []Interval{{ms(0), ms(3)}, {ms(3), ms(7)}, {ms(7), ms(9)}, {ms(1), ms(1)}}, []string{"flaky", "unknown", "non_flaky", "unknown"}, FlakyCoactivityBounds{ms(9), 3, 7}},
		{"zero_only", []Interval{{ms(2), ms(2)}}, []string{"unknown"}, FlakyCoactivityBounds{ms(0), 0, 0}},
		{"empty", nil, nil, FlakyCoactivityBounds{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := SummarizeFlakyCoactivityBounds(tc.rows, tc.labels)
			if err != nil || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %+v, %v; want %+v", got, err, tc.want)
			}
		})
	}
}

func TestFlakyCoactivityStrictRejectsUnknown(t *testing.T) {
	got, err := SummarizeFlakyCoactivity([]Interval{{ms(0), ms(6)}, {ms(1), ms(2)}}, []string{"flaky", "unknown"})
	if err == nil || got != (FlakyCoactivity{}) || strings.Contains(err.Error(), "unknown") {
		t.Fatalf("got %+v, %v", got, err)
	}
}

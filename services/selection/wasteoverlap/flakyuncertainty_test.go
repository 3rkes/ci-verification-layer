package wasteoverlap

import (
	"reflect"
	"slices"
	"testing"
)

func TestFlakyUncertainty1192Partition(t *testing.T) {
	for _, tc := range []struct {
		name                          string
		rows                          []Interval
		labels                        []string
		lower, upper, withFlaky, only int64
	}{
		{"example", []Interval{{ms(0), ms(5)}, {ms(2), ms(9)}, {ms(7), ms(8)}},
			[]string{"flaky", "unknown", "non_flaky"}, 2, 8, 3, 3},
		{"concurrent and masked", []Interval{{ms(0), ms(6)}, {ms(1), ms(8)}, {ms(2), ms(9)}, {ms(3), ms(5)}},
			[]string{"flaky", "unknown", "unknown", "non_flaky"}, 1, 7, 3, 3},
		{"touching", []Interval{{ms(0), ms(2)}, {ms(2), ms(5)}, {ms(5), ms(7)}},
			[]string{"flaky", "unknown", "non_flaky"}, 2, 5, 0, 3},
		{"unknown union", []Interval{{ms(1), ms(6)}, {ms(3), ms(8)}},
			[]string{"unknown", "unknown"}, 0, 7, 0, 7},
		{"nested", []Interval{{ms(0), ms(6)}, {ms(1), ms(3)}},
			[]string{"flaky", "unknown"}, 4, 6, 2, 0},
		{"masked", []Interval{{ms(1), ms(5)}, {ms(2), ms(4)}},
			[]string{"non_flaky", "unknown"}, 0, 0, 0, 0},
		{"empty", nil, nil, 0, 0, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bounds, err := SummarizeFlakyCoactivityBounds(tc.rows, tc.labels)
			if err != nil || bounds.FlakyOnlyLowerMS != tc.lower || bounds.FlakyOnlyUpperMS != tc.upper {
				t.Fatalf("unexpected bounds %+v, %v", bounds, err)
			}
			want := FlakyUncertainty{bounds, tc.withFlaky, tc.only}
			for range 2 {
				rows, labels := slices.Clone(tc.rows), slices.Clone(tc.labels)
				for i, r := range rows {
					rows[i] = Interval{ms(*r.StartMS), ms(*r.EndMS)}
				}
				got, err := SummarizeFlakyUncertainty(rows, labels)
				if err != nil || !reflect.DeepEqual(got, want) {
					t.Fatalf("got %+v, %v; want %+v", got, err, want)
				}
				if !reflect.DeepEqual(rows, tc.rows) || !slices.Equal(labels, tc.labels) {
					t.Fatal("inputs changed")
				}
				slices.Reverse(tc.rows)
				slices.Reverse(tc.labels)
			}
		})
	}
}

func TestFlakyUncertainty1192Invalid(t *testing.T) {
	valid := Interval{ms(0), ms(2)}
	for _, tc := range []struct {
		row   Interval
		label string
	}{
		{valid, " unknown"}, {valid, "FLAKY"}, {valid, ""},
		{Interval{nil, ms(5)}, "unknown"}, {Interval{ms(2), nil}, "flaky"},
		{Interval{ms(-1), ms(2)}, "unknown"}, {Interval{ms(3), ms(2)}, "non_flaky"},
	} {
		got, err := SummarizeFlakyUncertainty([]Interval{valid, tc.row}, []string{"flaky", tc.label})
		if err == nil || got != (FlakyUncertainty{}) {
			t.Fatalf("invalid %+v returned %+v, %v", tc, got, err)
		}
	}
	if got, err := SummarizeFlakyUncertainty([]Interval{valid}, nil); err == nil || got != (FlakyUncertainty{}) {
		t.Fatalf("missing label returned %+v, %v", got, err)
	}
}

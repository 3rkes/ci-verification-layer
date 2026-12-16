package wasteoverlap

import (
	"reflect"
	"slices"
	"testing"
)

func TestCheckDurations(t *testing.T) {
	const large = 1 << 53
	for _, tc := range []struct {
		name                string
		start, end, elapsed *int64
		want                DurationCounts
	}{
		{"six_disagrees", ms(10), ms(17), ms(6), DurationCounts{Disagreement: 1}},
		{"seven_agrees", ms(10), ms(17), ms(7), DurationCounts{Agreement: 1}},
		{"measured_empty", ms(10), ms(10), ms(0), DurationCounts{Agreement: 1}},
		{"missing_elapsed", ms(10), ms(10), nil, DurationCounts{Unavailable: 1}},
		{"missing_start", nil, ms(0), ms(0), DurationCounts{Unavailable: 1}},
		{"missing_end", ms(0), nil, ms(0), DurationCounts{Unavailable: 1}},
		{"large_agreement", ms(0), ms(large + 1), ms(large + 1), DurationCounts{Agreement: 1}},
		{"large_disagreement", ms(0), ms(large + 1), ms(large), DurationCounts{Disagreement: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := CheckDurations([]DurationSample{{Interval{tc.start, tc.end}, tc.elapsed}})
			if err != nil || got != tc.want {
				t.Fatalf("got %+v, %v, want %+v", got, err, tc.want)
			}
		})
	}
}

func TestCheckDurationsRejectsBatch(t *testing.T) {
	for name, bad := range map[string]DurationSample{
		"negative_start":           {Interval{ms(-1), nil}, nil},
		"negative_end":             {Interval{nil, ms(-1)}, nil},
		"negative_elapsed":         {Interval{}, ms(-1)},
		"reversed_without_elapsed": {Interval{ms(17), ms(10)}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := CheckDurations([]DurationSample{{Interval{ms(10), ms(17)}, ms(7)}, bad})
			if err == nil || got != (DurationCounts{}) {
				t.Fatalf("expected error and zero counts, got %+v, %v", got, err)
			}
		})
	}
}

func TestCheckDurationsOrderAndImmutability(t *testing.T) {
	samples := func() []DurationSample {
		return []DurationSample{
			{Interval{ms(10), ms(17)}, ms(6)},
			{Interval{ms(10), ms(17)}, ms(7)},
			{Interval{ms(3), nil}, ms(2)},
			{Interval{ms(0), ms(0)}, ms(0)},
		}
	}
	input, original := samples(), samples()
	want := DurationCounts{Agreement: 2, Disagreement: 1, Unavailable: 1}
	for i := 0; i < 2; i++ {
		got, err := CheckDurations(input)
		if err != nil || got != want {
			t.Fatalf("got %+v, %v, want %+v", got, err, want)
		}
		if !reflect.DeepEqual(input, original) {
			t.Fatal("input changed")
		}
		slices.Reverse(input)
		slices.Reverse(original)
	}
}

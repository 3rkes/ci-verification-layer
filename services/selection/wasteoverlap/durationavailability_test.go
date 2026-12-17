package wasteoverlap

import (
	"math"
	"reflect"
	"slices"
	"testing"
)

func TestSummarizeDurationAvailability1193(t *testing.T) {
	mixed := func() []DurationSample {
		return []DurationSample{
			{Interval{nil, ms(8)}, ms(5)},
			{Interval{ms(2), ms(9)}, nil},
			{Interval{ms(3), nil}, nil},
			{Interval{ms(1), ms(4)}, ms(3)},
		}
	}
	want := DurationAvailability{
		Details: DurationDetails{
			Counts:       DurationCounts{Agreement: 1, Unavailable: 3},
			Corroborated: DurationTotal{MS: 3, Observed: true},
			Unverified:   DurationTotal{MS: 5, Observed: true},
		},
		ElapsedOnly: 1, EndpointsOnly: 1, Neither: 1,
		EndpointOnlySpan: DurationTotal{MS: 7, Observed: true},
	}
	rows, before := mixed(), mixed()
	for range 2 {
		got, err := SummarizeDurationAvailability(rows)
		if err != nil || got != want {
			t.Fatalf("got %+v, %v, want %+v", got, err, want)
		}
		if !reflect.DeepEqual(rows, before) {
			t.Fatal("input measurements changed")
		}
		slices.Reverse(rows)
		slices.Reverse(before)
	}
}

func TestDurationAvailabilityTotals1193(t *testing.T) {
	for _, tc := range []struct {
		name string
		rows []DurationSample
		want DurationTotal
	}{
		{"unknown", nil, DurationTotal{}},
		{"zero", []DurationSample{{Interval{ms(6), ms(6)}, nil}}, DurationTotal{Observed: true}},
		{"overflow", []DurationSample{
			{Interval{ms(0), ms(math.MaxInt64)}, nil},
			{Interval{ms(3), ms(4)}, nil},
		}, DurationTotal{Observed: true, Overflow: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			n := len(tc.rows)
			want := DurationAvailability{
				Details:       DurationDetails{Counts: DurationCounts{Unavailable: n}},
				EndpointsOnly: n, EndpointOnlySpan: tc.want,
			}
			got, err := SummarizeDurationAvailability(tc.rows)
			if err != nil || got != want {
				t.Fatalf("got %+v, %v, want %+v", got, err, want)
			}
		})
	}
}

func TestDurationAvailabilityRejectsBatch1193(t *testing.T) {
	got, err := SummarizeDurationAvailability([]DurationSample{
		{Interval{ms(1), ms(8)}, nil},
		{Interval{ms(9), ms(2)}, nil},
	})
	if err == nil || got != (DurationAvailability{}) {
		t.Fatalf("expected error and empty report, got %+v, %v", got, err)
	}
}

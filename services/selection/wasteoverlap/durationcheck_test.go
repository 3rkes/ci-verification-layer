package wasteoverlap

import (
	"math"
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

func observedDuration(ms int64) DurationTotal {
	return DurationTotal{MS: ms, Observed: true}
}

func checkDurationReport(t *testing.T, samples []DurationSample, want DurationDetails) {
	t.Helper()
	got, err := CheckDurationsDetailed(samples)
	if err != nil || got != want {
		t.Fatalf("details = %+v, %v, want %+v", got, err, want)
	}
	counts, err := CheckDurations(samples)
	if err != nil || counts != got.Counts {
		t.Fatalf("legacy counts = %+v, %v, want %+v", counts, err, got.Counts)
	}
}

func TestDurationDetailsPartitionAndOrder(t *testing.T) {
	fixture := func() []DurationSample {
		return []DurationSample{
			{Interval{ms(0), ms(5)}, ms(5)},
			{Interval{ms(10), ms(15)}, ms(8)},
			{Interval{ms(math.MaxInt64 - 5), ms(math.MaxInt64)}, ms(2)},
			{Interval{}, ms(4)},
		}
	}
	want := DurationDetails{
		Counts:       DurationCounts{Agreement: 1, Disagreement: 2, Unavailable: 1},
		Corroborated: observedDuration(5), Contradicted: observedDuration(10),
		Unverified: observedDuration(4), Longer: observedDuration(3), Shorter: observedDuration(3),
	}
	samples, original := fixture(), fixture()
	for range 2 {
		before := slices.Clone(samples)
		checkDurationReport(t, samples, want)
		if !slices.Equal(samples, before) || !reflect.DeepEqual(samples, original) {
			t.Fatal("caller samples or pointed-to measurements changed")
		}
		slices.Reverse(samples)
		slices.Reverse(original)
	}
}

func TestDurationDetailsMissingAndMeasuredZero(t *testing.T) {
	checkDurationReport(t, nil, DurationDetails{})
	checkDurationReport(t, []DurationSample{
		{Interval{ms(1), ms(9)}, nil}, {Interval{}, nil},
	}, DurationDetails{Counts: DurationCounts{Unavailable: 2}})
	zero := observedDuration(0)
	checkDurationReport(t, []DurationSample{
		{Interval{ms(0), ms(0)}, ms(0)},
		{Interval{ms(1), ms(9)}, ms(0)},
		{Interval{nil, ms(1)}, ms(0)},
		{Interval{ms(1), nil}, ms(0)},
	}, DurationDetails{
		Counts:       DurationCounts{Agreement: 1, Disagreement: 1, Unavailable: 2},
		Corroborated: zero, Contradicted: zero, Unverified: zero,
		Longer: zero, Shorter: observedDuration(8),
	})
}

func TestDurationDetailsOverflowIsIndependent(t *testing.T) {
	const limit = math.MaxInt64
	overflow := DurationTotal{Observed: true, Overflow: true}
	samples := []DurationSample{
		{Interval{ms(0), ms(limit)}, ms(limit)},
		{Interval{ms(0), ms(1)}, ms(1)},
		{Interval{ms(0), ms(1)}, ms(limit)},
		{Interval{ms(0), ms(0)}, ms(1)},
		{Interval{}, ms(limit)},
		{Interval{}, ms(1)},
		{Interval{ms(0), ms(limit)}, ms(0)},
		{Interval{ms(0), ms(1)}, ms(0)},
	}
	want := DurationDetails{
		Counts:       DurationCounts{Agreement: 2, Disagreement: 4, Unavailable: 2},
		Corroborated: overflow, Contradicted: overflow, Unverified: overflow,
		Longer: observedDuration(limit), Shorter: overflow,
	}
	checkDurationReport(t, samples, want)
	samples = append(samples, DurationSample{Interval{ms(0), ms(0)}, ms(1)})
	want.Counts.Disagreement++
	want.Longer = overflow
	checkDurationReport(t, samples, want)
	slices.Reverse(samples)
	checkDurationReport(t, samples, want)
}

func TestDurationDetailsLateInvalidVoidsBatch(t *testing.T) {
	for message, bad := range map[string]DurationSample{
		"negative time measurement": {Interval{nil, ms(-12345)}, nil},
		"reversed interval":         {Interval{ms(12345), ms(12344)}, nil},
	} {
		samples := []DurationSample{
			{Interval{ms(1), ms(6)}, ms(7)},
			{Interval{}, ms(math.MaxInt64)}, {Interval{}, ms(1)}, bad,
		}
		got, err := CheckDurationsDetailed(samples)
		if got != (DurationDetails{}) || err == nil || err.Error() != message {
			t.Fatalf("invalid details or diagnostic: %+v, %v", got, err)
		}
		counts, err := CheckDurations(samples)
		if counts != (DurationCounts{}) || err == nil || err.Error() != message {
			t.Fatalf("invalid legacy projection: %+v, %v", counts, err)
		}
	}
}

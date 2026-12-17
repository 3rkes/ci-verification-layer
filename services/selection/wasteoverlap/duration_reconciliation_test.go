package wasteoverlap

import (
	"math"
	"math/big"
	"testing"
)

func TestDurationReconciliation1283(t *testing.T) {
	ms := func(n int64) *int64 { return &n }
	known := func(n int64) DurationTotal { return DurationTotal{MS: n, Observed: true} }
	check := func(t *testing.T, rows []DurationSample, want DurationAvailability) {
		t.Helper()
		counts, err := CheckDurations(rows)
		if err != nil || counts != want.Details.Counts {
			t.Errorf("CheckDurations = %+v, %v, want %+v", counts, err, want.Details.Counts)
		}
		details, err := CheckDurationsDetailed(rows)
		if err != nil || details != want.Details {
			t.Errorf("CheckDurationsDetailed = %+v, %v, want %+v", details, err, want.Details)
		}
		got, err := SummarizeDurationAvailability(rows)
		if err != nil || got != want {
			t.Fatalf("SummarizeDurationAvailability = %+v, %v, want %+v", got, err, want)
		}
		if got.ElapsedOnly+got.EndpointsOnly+got.Neither != counts.Unavailable || counts.Agreement+counts.Disagreement+counts.Unavailable != len(rows) {
			t.Errorf("attempt counts do not reconcile for %d rows: %+v", len(rows), got)
		}
		var reported, partition big.Int
		for _, row := range rows {
			if row.ElapsedMS != nil {
				reported.Add(&reported, big.NewInt(*row.ElapsedMS))
			}
		}
		for _, total := range []DurationTotal{details.Corroborated, details.Contradicted, details.Unverified} {
			if total.Overflow {
				t.Fatal("unexpected overflow in elapsed partition")
			}
			partition.Add(&partition, big.NewInt(total.MS))
		}
		if partition.Cmp(&reported) != 0 {
			t.Errorf("elapsed partition = %s, reported %s", &partition, &reported)
		}
	}

	t.Run("measured_zero_and_missing", func(t *testing.T) {
		check(t, []DurationSample{
			{Interval{ms(4), ms(4)}, ms(0)},
			{Interval{ms(4), nil}, ms(0)},
			{Interval{ms(4), ms(4)}, nil},
			{},
		}, DurationAvailability{
			Details:     DurationDetails{Counts: DurationCounts{Agreement: 1, Unavailable: 3}, Corroborated: known(0), Unverified: known(0)},
			ElapsedOnly: 1, EndpointsOnly: 1, Neither: 1, EndpointOnlySpan: known(0),
		})
	})

	t.Run("opposite_errors_and_partial_endpoints", func(t *testing.T) {
		// The two 5 ms spans have 10 ms reported in total but both disagree.
		check(t, []DurationSample{
			{Interval{ms(2), ms(9)}, ms(7)},
			{Interval{ms(3), ms(8)}, ms(10)},
			{Interval{ms(6), ms(11)}, ms(0)},
			{Interval{nil, ms(9)}, ms(3)},
			{Interval{ms(2), nil}, ms(8)},
			{ElapsedMS: ms(2)},
			{Interval{ms(9), ms(15)}, nil},
			{Interval{ms(1), nil}, nil},
			{Interval{nil, ms(6)}, nil},
		}, DurationAvailability{
			Details: DurationDetails{
				Counts:       DurationCounts{Agreement: 1, Disagreement: 2, Unavailable: 6},
				Corroborated: known(9 - 2), Contradicted: known(10 + 0), Unverified: known(3 + 8 + 2),
				Longer: known(10 - (8 - 3)), Shorter: known((11 - 6) - 0),
			},
			ElapsedOnly: 3, EndpointsOnly: 1, Neither: 2, EndpointOnlySpan: known(15 - 9),
		})
	})

	t.Run("isolated_span_overflow", func(t *testing.T) {
		rows := []DurationSample{
			{Interval{ms(0), ms(math.MaxInt64)}, nil},
			{Interval{ms(1), ms(2)}, nil},
			{Interval{ms(2), ms(5)}, ms(3)},
			{Interval{ms(2), ms(6)}, ms(5)},
			{Interval{ms(2), ms(6)}, ms(2)},
			{ElapsedMS: ms(7)},
		}
		var spans big.Int
		for _, row := range rows[:2] {
			span := new(big.Int).Sub(big.NewInt(*row.Interval.EndMS), big.NewInt(*row.Interval.StartMS))
			spans.Add(&spans, span)
		}
		if spans.IsInt64() {
			t.Fatal("control must exceed int64")
		}
		check(t, rows, DurationAvailability{
			Details: DurationDetails{
				Counts:       DurationCounts{Agreement: 1, Disagreement: 2, Unavailable: 3},
				Corroborated: known(3), Contradicted: known(5 + 2), Unverified: known(7),
				Longer: known(5 - 4), Shorter: known(4 - 2),
			},
			ElapsedOnly: 1, EndpointsOnly: 2, EndpointOnlySpan: DurationTotal{Observed: true, Overflow: true},
		})
	})
}

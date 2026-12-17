package wasteoverlap

import (
	"errors"
	"sort"
)

// FlakyCoactivity partitions observed union time on one job clock.
type FlakyCoactivity struct {
	FlakyOnlyMS, NonFlakyOnlyMS, BothMS int64
}

// SummarizeFlakyCoactivity takes distinct half-open intervals with one
// independently assigned label ("flaky" or "non_flaky") per row, in order.
// An incomplete row could change exclusivity, so any error voids the report.
func SummarizeFlakyCoactivity(rows []Interval, labels []string) (FlakyCoactivity, error) {
	result, err := sweepFlakyCoactivity(rows, labels, false)
	return result.FlakyCoactivity, err
}

// FlakyCoactivityBounds reports observed occupancy and the attainable range
// of time with flaky work but no non-flaky work. OccupiedMS is nil for no rows.
type FlakyCoactivityBounds struct {
	OccupiedMS                         *int64
	FlakyOnlyLowerMS, FlakyOnlyUpperMS int64
}

// SummarizeFlakyCoactivityBounds also accepts "unknown" for any interval
// that could belong to either class. All endpoints are still required.
func SummarizeFlakyCoactivityBounds(rows []Interval, labels []string) (FlakyCoactivityBounds, error) {
	result, err := sweepFlakyCoactivity(rows, labels, true)
	if err != nil {
		return FlakyCoactivityBounds{}, err
	}
	observed, err := ExactOccupancy(rows)
	if err != nil {
		return FlakyCoactivityBounds{}, err
	}
	return FlakyCoactivityBounds{
		OccupiedMS:       observed.OccupiedMS,
		FlakyOnlyLowerMS: result.FlakyOnlyMS,
		FlakyOnlyUpperMS: result.FlakyOnlyMS + result.uncertainMS,
	}, nil
}

type coactivitySweep struct {
	FlakyCoactivity
	uncertainMS int64
}

func sweepFlakyCoactivity(rows []Interval, labels []string, allowUnknown bool) (coactivitySweep, error) {
	if len(rows) != len(labels) {
		return coactivitySweep{}, errors.New("expected one classification per interval")
	}
	type event struct {
		at                       int64
		flaky, nonFlaky, unknown int
	}
	var events []event
	for i, row := range rows {
		if row.StartMS == nil || row.EndMS == nil {
			return coactivitySweep{}, errors.New("missing interval endpoint")
		}
		start, end := *row.StartMS, *row.EndMS
		if start < 0 || end < start {
			return coactivitySweep{}, errors.New("negative or reversed interval")
		}
		begin, finish := event{at: start}, event{at: end}
		switch {
		case labels[i] == "flaky":
			begin.flaky, finish.flaky = 1, -1
		case labels[i] == "non_flaky":
			begin.nonFlaky, finish.nonFlaky = 1, -1
		case allowUnknown && labels[i] == "unknown":
			begin.unknown, finish.unknown = 1, -1
		default:
			return coactivitySweep{}, errors.New("unsupported classification")
		}
		events = append(events, begin, finish)
	}
	sort.Slice(events, func(i, j int) bool { return events[i].at < events[j].at })
	var result coactivitySweep
	var previous int64
	var flaky, nonFlaky, unknown int
	for _, e := range events {
		// Charge the preceding span before changing counts. Ties add zero time.
		elapsed := e.at - previous
		switch {
		case unknown > 0:
			// Assigning every unknown to non-flaky minimizes exclusivity.
			// Assigning all to flaky adds exactly these disjoint spans.
			if nonFlaky == 0 {
				result.uncertainMS += elapsed
			}
		case flaky > 0 && nonFlaky > 0:
			result.BothMS += elapsed
		case flaky > 0:
			result.FlakyOnlyMS += elapsed
		case nonFlaky > 0:
			result.NonFlakyOnlyMS += elapsed
		}
		flaky += e.flaky
		nonFlaky += e.nonFlaky
		unknown += e.unknown
		previous = e.at
	}
	return result, nil
}

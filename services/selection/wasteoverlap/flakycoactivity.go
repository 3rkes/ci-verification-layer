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
	if len(rows) != len(labels) {
		return FlakyCoactivity{}, errors.New("expected one classification per interval")
	}
	type event struct {
		at              int64
		flaky, nonFlaky int
	}
	var events []event
	for i, row := range rows {
		if row.StartMS == nil || row.EndMS == nil {
			return FlakyCoactivity{}, errors.New("missing interval endpoint")
		}
		start, end := *row.StartMS, *row.EndMS
		if start < 0 || end < start {
			return FlakyCoactivity{}, errors.New("negative or reversed interval")
		}
		switch labels[i] {
		case "flaky":
			events = append(events, event{start, 1, 0}, event{end, -1, 0})
		case "non_flaky":
			events = append(events, event{start, 0, 1}, event{end, 0, -1})
		default:
			return FlakyCoactivity{}, errors.New("unsupported classification")
		}
	}
	sort.Slice(events, func(i, j int) bool { return events[i].at < events[j].at })
	var result FlakyCoactivity
	var previous int64
	var flaky, nonFlaky int
	for _, e := range events {
		// Charge the preceding span before changing counts. Ties add zero time.
		elapsed := e.at - previous
		switch {
		case flaky > 0 && nonFlaky > 0:
			result.BothMS += elapsed
		case flaky > 0:
			result.FlakyOnlyMS += elapsed
		case nonFlaky > 0:
			result.NonFlakyOnlyMS += elapsed
		}
		flaky += e.flaky
		nonFlaky += e.nonFlaky
		previous = e.at
	}
	return result, nil
}

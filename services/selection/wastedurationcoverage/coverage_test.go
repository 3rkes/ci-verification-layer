package wastedurationcoverage

import (
	"fmt"
	"testing"
)

// Each row is a synthetic occurrence. A nil timer means no measurement.
type occurrence struct {
	id         string
	classified bool
	seconds    *int
}

type coverage struct {
	classified, occurrences            int
	classifiedSeconds, observedSeconds int
	measured                           int
	completeShare                      string
}

func summarize(rows []occurrence) coverage {
	var c coverage
	seen := make(map[string]bool)
	for _, row := range rows {
		if seen[row.id] {
			continue
		}
		seen[row.id] = true
		c.occurrences++
		if row.classified {
			c.classified++
		}
		if row.seconds == nil {
			continue
		}
		c.measured++
		c.observedSeconds += *row.seconds
		if row.classified {
			c.classifiedSeconds += *row.seconds
		}
	}
	switch {
	case c.measured == 0 || c.measured < c.occurrences:
		c.completeShare = "unknown"
	case c.observedSeconds == 0:
		c.completeShare = "undefined (zero denominator)"
	default:
		c.completeShare = fmt.Sprintf("%d/%d", c.classifiedSeconds, c.observedSeconds)
	}
	return c
}

func TestOccurrenceVsDurationCoverage(t *testing.T) {
	ten, zero, ninety := 10, 0, 90
	rows := []occurrence{
		{"a", true, &ten}, {"b", true, &zero},
		{"c", false, &ninety}, {"d", false, nil},
	}
	mixed := coverage{2, 4, 10, 100, 3, "unknown"}
	for _, tc := range []struct {
		name string
		rows []occurrence
		want coverage
	}{
		{"mixed", rows, mixed},
		{"identical redelivery", append(append([]occurrence{}, rows...), rows...), mixed},
		{"verified zero pool", []occurrence{rows[1]}, coverage{1, 1, 0, 0, 1, "undefined (zero denominator)"}},
		{"unknown pool", []occurrence{rows[3]}, coverage{0, 1, 0, 0, 0, "unknown"}},
		{"fully measured", rows[:3], coverage{2, 3, 10, 100, 3, "10/100"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := summarize(tc.rows); got != tc.want {
				t.Fatalf("synthetic coverage = %+v, want %+v", got, tc.want)
			}
		})
	}
}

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
	type evidence struct {
		classified bool
		seconds    *int
		conflict   bool
	}
	byID := make(map[string]evidence)
	for _, row := range rows {
		e := byID[row.id]
		e.classified = e.classified || row.classified
		if row.seconds != nil {
			if e.seconds == nil {
				e.seconds = row.seconds
			} else if *e.seconds != *row.seconds {
				e.conflict = true
			}
		}
		byID[row.id] = e
	}

	var c coverage
	for _, row := range byID {
		c.occurrences++
		if row.classified {
			c.classified++
		}
		if row.seconds == nil || row.conflict {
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
	thirty := 30
	other := occurrence{"a", true, &thirty}
	conflict := coverage{2, 3, 0, 90, 2, "unknown"}
	for _, tc := range []struct {
		name string
		rows []occurrence
		want coverage
	}{
		{"mixed", rows, mixed},
		{"conflict 10 then 30", []occurrence{rows[0], rows[1], rows[2], other}, conflict},
		{"conflict 30 then 10", []occurrence{other, rows[1], rows[2], rows[0]}, conflict},
		{"identical 10s replay", []occurrence{rows[0], rows[1], rows[2], rows[0]}, coverage{2, 3, 10, 100, 3, "10/100"}},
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

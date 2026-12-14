package projectionrostercheck

import "testing"

func job(name string, attempt int) Identity {
	return Identity{"fixture", "revision", "run", name, attempt}
}

func TestProjectionRoster(t *testing.T) {
	// Pin the expected roster independently from the captured deliveries.
	roster := []Identity{job("build", 1), job("build", 2), job("missing", 1), job("reversed", 1)}
	first, second := int64(61), int64(2)
	rows := []Delivery{
		{job("build", 1), &first},
		{job("build", 1), &first},
		{job("build", 2), &second},
		{job("missing", 1), nil},
		{job("reversed", 1), nil},
	}
	substitute := append([]Delivery(nil), rows...)
	substitute[4].Attempt = 2
	conflict := append([]Delivery(nil), rows...)
	disputed := int64(60)
	conflict[1].Seconds = &disputed
	for _, tc := range []struct {
		name string
		rows []Delivery
		want Summary
	}{
		{"five_deliveries_exact_retry", rows, Summary{Complete, 4, 4, 0, 0, 2, 63}},
		{"drop_first_missing", append(append([]Delivery(nil), rows[:3]...), rows[4]), Summary{RosterMismatch, 4, 3, 1, 0, 2, 63}},
		{"drop_first_reversed", rows[:4], Summary{RosterMismatch, 4, 3, 1, 0, 2, 63}},
		{"conflict_preserves_second_build", conflict, Summary{ConflictingTime, 4, 4, 0, 0, 1, 2}},
		{"substitute_unknown_attempt", substitute, Summary{RosterMismatch, 4, 4, 1, 1, 2, 63}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := Check(roster, tc.rows); got != tc.want {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

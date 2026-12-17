package nightfixture

import "testing"

func TestIncompleteSnapshotPrecedence(t *testing.T) {
	target, row := fixture()
	disagreement := row
	disagreement.Outcome = "success"
	independent := row
	independent.AttemptID = "2"
	missing := row
	missing.RunID = ""
	invalid := row
	invalid.RunID = "run-b"
	invalid.StartedUTC = "2026-12-13T00:00:60Z"

	// Retained attempts are partial evidence. Misses remain unknown.
	mixed := []Candidate{row, row, disagreement, missing, independent}
	for _, tc := range []struct {
		name  string
		rows  []Candidate
		state State
		want  []Candidate
	}{
		{"Conflict", mixed, Conflict, []Candidate{independent}},
		{"InvalidUTC", append(mixed, invalid), Invalid, nil},
		{"Insufficient", []Candidate{missing, independent, independent}, Insufficient, []Candidate{independent}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows := tc.rows
			var permute func(int)
			permute = func(i int) {
				if i == len(rows) {
					check(t, target, Snapshot{Complete: false, Rows: rows}, tc.state, tc.want...)
					return
				}
				for j := i; j < len(rows); j++ {
					rows[i], rows[j] = rows[j], rows[i]
					permute(i + 1)
					rows[i], rows[j] = rows[j], rows[i]
				}
			}
			permute(0)
		})
	}
}

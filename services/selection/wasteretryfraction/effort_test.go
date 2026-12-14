package wasteretryfraction

import "testing"

type attempt struct {
	id, outcome string
	seconds     int
}

type totals struct {
	failed, successful, observed, verifiedFailure int
}

func reconcile(rows []attempt, originalID string) totals {
	var result totals
	for _, row := range rows {
		result.observed += row.seconds
		switch row.outcome {
		case "failed":
			result.failed += row.seconds
			if row.id == originalID {
				result.verifiedFailure += row.seconds
			}
		case "passed":
			result.successful += row.seconds
		}
	}
	return result
}

func TestOriginalFailureEffort(t *testing.T) {
	// Synthetic timing records, independent of the identity receipt below.
	rows := []attempt{{"run-a", "failed", 17}, {"run-b", "passed", 43}}
	// The observation roster is pinned independently of attribution.
	roster := [2]attempt{{"run-a", "failed", 17}, {"run-b", "passed", 43}}
	if len(rows) != len(roster) {
		t.Fatalf("observed %d attempts, want %d", len(rows), len(roster))
	}
	for i, want := range roster {
		if rows[i] != want {
			t.Fatalf("attempt %d = %+v, want %+v", i, rows[i], want)
		}
	}

	for _, tc := range []struct {
		name, receiptOriginalID string
		wantEffort              int
	}{
		{"verified_original", "run-a", 17},
		{"unverified_original", "unmatched-id", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := reconcile(rows, tc.receiptOriginalID)
			want := totals{failed: 17, successful: 43, observed: 60, verifiedFailure: tc.wantEffort}
			if got != want {
				t.Fatalf("totals = %+v, want %+v", got, want)
			}
		})
	}
}

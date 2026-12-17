package reasonstorefs

import (
	"errors"
	"math"
	"testing"

	ev "github.com/3rkes/ci-verification-layer/services/selection/reasonevidence"
)

func TestEmptyDecisionIsImmutable(t *testing.T) {
	const (
		emptyID   ev.DecisionID = "synthetic-empty"
		scoredID  ev.DecisionID = "synthetic-scored"
		testID    ev.TestID     = "synthetic-test"
		wantScore               = 0.12345678901234568
	)

	for _, tc := range []struct {
		name           string
		firstAllocated bool
	}{
		{"nil-first", false},
		{"allocated-first", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			reopenEmptyDecision := func() *Store {
				t.Helper()
				s, err := Open(dir)
				if err != nil {
					t.Fatal(err)
				}
				return s
			}
			saveEmptyDecision := func(s *Store, id ev.DecisionID, allocated bool) error {
				if allocated {
					return s.Save(id, []ev.TestID{}, map[ev.TestID]ev.Reason{})
				}
				return s.Save(id, nil, nil)
			}
			saveScoredDecision := func(s *Store, id ev.DecisionID) error {
				score := wantScore
				return s.Save(id, []ev.TestID{testID}, map[ev.TestID]ev.Reason{
					testID: {Rule: ev.ModelScore, Score: &score},
				})
			}

			if err := saveEmptyDecision(reopenEmptyDecision(), emptyID, tc.firstAllocated); err != nil {
				t.Fatalf("initial empty save: %v", err)
			}
			s := reopenEmptyDecision()
			if err := saveEmptyDecision(s, emptyID, !tc.firstAllocated); err != nil {
				t.Fatalf("equivalent empty retry: %v", err)
			}
			if err := saveScoredDecision(s, emptyID); !errors.Is(err, ev.ErrFullSuite) {
				t.Fatalf("extend empty decision: got %v, want ErrFullSuite", err)
			}
			s = reopenEmptyDecision()
			if got, err := s.Lookup(emptyID, testID); got != (ev.Reason{}) || !errors.Is(err, ev.ErrFullSuite) {
				t.Fatalf("empty lookup = %#v, %v; want zero reason and ErrFullSuite", got, err)
			}

			// The same test and score are valid under an independent decision.
			if err := saveScoredDecision(s, scoredID); err != nil {
				t.Fatalf("save independent decision: %v", err)
			}
			if err := saveEmptyDecision(reopenEmptyDecision(), scoredID, tc.firstAllocated); !errors.Is(err, ev.ErrFullSuite) {
				t.Fatalf("replace scored decision: got %v, want ErrFullSuite", err)
			}
			s = reopenEmptyDecision()
			got, err := s.Lookup(scoredID, testID)
			if err != nil || got.Rule != ev.ModelScore || got.Score == nil {
				t.Fatalf("independent lookup = %#v, %v; want model score", got, err)
			}
			if math.Float64bits(*got.Score) != math.Float64bits(wantScore) {
				t.Fatalf("score = %.17g, want %.17g", *got.Score, wantScore)
			}
			if got, err := s.Lookup(emptyID, testID); got != (ev.Reason{}) || !errors.Is(err, ev.ErrFullSuite) {
				t.Fatalf("independent save changed empty lookup: %#v, %v", got, err)
			}
		})
	}
}

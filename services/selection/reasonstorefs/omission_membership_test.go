package reasonstorefs

import (
	"errors"
	"reflect"
	"testing"

	ev "github.com/3rkes/ci-verification-layer/services/selection/reasonevidence"
)

func membershipReasons1713() map[ev.TestID]ev.Reason {
	low, high := 0.125, 0.375
	return map[ev.TestID]ev.Reason{
		"a": {Rule: ev.OutsideGraph},
		"b": {Rule: ev.ModelScore, Score: &low},
		"c": {Rule: ev.ModelScore, Score: &high},
	}
}

func TestSaveRequiresExactOmissionMembership(t *testing.T) {
	const decision ev.DecisionID = "membership"
	for _, tc := range []struct {
		name    string
		omitted []ev.TestID
	}{
		{"replace first", []ev.TestID{"other", "b", "c"}},
		{"replace middle", []ev.TestID{"a", "other", "c"}},
		{"replace last", []ev.TestID{"a", "b", "other"}},
		{"duplicate", []ev.TestID{"a", "b", "a"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			s := openTest(t, dir)
			calls := 0
			s.checkpoint = func(bool) error {
				calls++
				return nil
			}
			if err := s.Save(decision, tc.omitted, membershipReasons1713()); !errors.Is(err, ev.ErrFullSuite) {
				t.Errorf("Save mismatched roster returned %v, want ErrFullSuite", err)
			}
			if calls != 0 {
				t.Errorf("publish checkpoint called %d times, want zero", calls)
			}

			s = openTest(t, dir)
			for _, id := range []ev.TestID{"a", "b", "c", "other"} {
				got, err := s.Lookup(decision, id)
				if !errors.Is(err, ev.ErrFullSuite) || got != (ev.Reason{}) {
					t.Errorf("Lookup(%q) after rejection = %+v, %v, want zero reason and ErrFullSuite", id, got, err)
				}
			}

			if err := s.Save(decision, []ev.TestID{"c", "b", "a"}, membershipReasons1713()); err != nil {
				t.Fatalf("Save corrected roster failed: %v", err)
			}
			s = openTest(t, dir)
			for id, want := range membershipReasons1713() {
				got, err := s.Lookup(decision, id)
				if err != nil || !reflect.DeepEqual(got, want) {
					t.Errorf("Lookup(%q) after restart = %+v, %v, want %+v", id, got, err, want)
				}
			}
		})
	}
}

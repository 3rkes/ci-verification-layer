package reasonstorefs

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"testing"

	ev "github.com/3rkes/ci-verification-layer/services/selection/reasonevidence"
)

func TestLookupRejectsInvalidSiblingReason(t *testing.T) {
	const id ev.DecisionID = "semantic-batch"
	score, high := 0.25, 1.25
	for _, tc := range []struct {
		name    string
		sibling ev.Reason
		valid   bool
	}{
		{"valid mixed batch", ev.Reason{Rule: ev.ModelScore, Score: &score}, true},
		{"missing model score", ev.Reason{Rule: ev.ModelScore}, false},
		{"out of range score", ev.Reason{Rule: ev.ModelScore, Score: &high}, false},
		{"unknown rule", ev.Reason{Rule: "unknown"}, false},
		{"graph with score", ev.Reason{Rule: ev.OutsideGraph, Score: &score}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			store := openTest(t, dir)
			reasons := map[ev.TestID]ev.Reason{
				"graph":   {Rule: ev.OutsideGraph},
				"sibling": tc.sibling,
			}
			// Bypass Save so only the sibling's semantics can invalidate the record.
			body, err := json.Marshal(batch{Decision: id, Reasons: reasons})
			if err != nil {
				t.Fatal(err)
			}
			sum := sha256.Sum256(body)
			if err := os.WriteFile(store.path(id), append(sum[:], body...), 0600); err != nil {
				t.Fatal(err)
			}

			reopened := openTest(t, dir)
			for _, test := range []ev.TestID{"graph", "sibling"} {
				got, err := reopened.Lookup(id, test)
				if tc.valid {
					if err != nil || !reflect.DeepEqual(got, reasons[test]) {
						t.Errorf("Lookup(%q) = %#v, %v; want %#v, nil", test, got, err, reasons[test])
					}
				} else if got != (ev.Reason{}) || !errors.Is(err, ev.ErrFullSuite) {
					t.Errorf("Lookup(%q) = %#v, %v; want zero reason and ErrFullSuite", test, got, err)
				}
			}
		})
	}
}

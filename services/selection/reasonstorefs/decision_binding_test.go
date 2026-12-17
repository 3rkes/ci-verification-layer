package reasonstorefs

import (
	"bytes"
	"errors"
	"os"
	"reflect"
	"testing"

	ev "github.com/3rkes/ci-verification-layer/services/selection/reasonevidence"
)

func bindingReasons1611(score float64) map[ev.TestID]ev.Reason {
	return map[ev.TestID]ev.Reason{
		"model": {Rule: ev.ModelScore, Score: &score},
		"rule":  {Rule: ev.OutsideGraph},
	}
}

func verifyDecision1611(t *testing.T, s *Store, id ev.DecisionID, score float64) {
	t.Helper()
	for test, want := range bindingReasons1611(score) {
		got, err := s.Lookup(id, test)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("Lookup(%q, %q) = %+v, %v; want %+v", id, test, got, err, want)
		}
	}
}

func readRecord1611(t *testing.T, path string) []byte {
	t.Helper()
	record, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return record
}

// Copy the entire published record so the checksum and canonical body still agree.
func transplant1611(t *testing.T) (dir string, recordA, recordB []byte) {
	t.Helper()
	dir = t.TempDir()
	s := openTest(t, dir)
	for id, score := range map[ev.DecisionID]float64{"A": 0.25, "B": 0.75} {
		if err := s.Save(id, []ev.TestID{"model", "rule"}, bindingReasons1611(score)); err != nil {
			t.Fatalf("Save(%q): %v", id, err)
		}
	}
	verifyDecision1611(t, s, "A", 0.25)
	verifyDecision1611(t, s, "B", 0.75)
	recordA = readRecord1611(t, s.path("A"))
	recordB = readRecord1611(t, s.path("B"))
	if err := os.WriteFile(s.path("B"), recordA, 0600); err != nil {
		t.Fatal(err)
	}
	return dir, recordA, recordB
}

func TestLookupRejectsTransplantedDecision(t *testing.T) {
	dir, _, _ := transplant1611(t)
	s := openTest(t, dir)
	for _, test := range []ev.TestID{"model", "rule"} {
		got, err := s.Lookup("B", test)
		if got != (ev.Reason{}) || !errors.Is(err, ev.ErrFullSuite) {
			t.Errorf("Lookup(B, %q) = %+v, %v; want zero reason and ErrFullSuite", test, got, err)
		}
	}
	verifyDecision1611(t, s, "A", 0.25)
}

func TestSavePreservesTransplantedRecord(t *testing.T) {
	dir, recordA, recordB := transplant1611(t)
	s := openTest(t, dir)
	err := s.Save("B", []ev.TestID{"model", "rule"}, bindingReasons1611(0.75))
	if !errors.Is(err, ev.ErrFullSuite) {
		t.Errorf("retry Save(B) = %v; want ErrFullSuite", err)
	}
	if !bytes.Equal(readRecord1611(t, s.path("B")), recordA) {
		t.Fatal("retry changed the transplanted record")
	}
	if err := os.WriteFile(s.path("B"), recordB, 0600); err != nil {
		t.Fatal(err)
	}
	reopened := openTest(t, dir)
	verifyDecision1611(t, reopened, "A", 0.25)
	verifyDecision1611(t, reopened, "B", 0.75)
}

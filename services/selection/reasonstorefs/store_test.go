package reasonstorefs

import (
	"errors"
	"math"
	"os"
	"testing"

	ev "github.com/3rkes/ci-verification-layer/services/selection/reasonevidence"
)

const decision ev.DecisionID = "../ synthetic/決定 "

var ids = []ev.TestID{"../case", " case ", "é", "e\u0301"}

func openTest(t *testing.T, dir string) *Store {
	t.Helper()
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func fixture(value float64) map[ev.TestID]ev.Reason {
	zero := 0.0
	negZero := math.Copysign(0, -1)
	return map[ev.TestID]ev.Reason{
		ids[0]: {Rule: ev.OutsideGraph},
		ids[1]: {Rule: ev.ModelScore, Score: &negZero},
		ids[2]: {Rule: ev.ModelScore, Score: &zero},
		ids[3]: {Rule: ev.ModelScore, Score: &value},
	}
}

func check(t *testing.T, s ev.Store, want map[ev.TestID]ev.Reason) {
	t.Helper()
	for id, r := range want {
		got, err := s.Lookup(decision, id)
		if err != nil || got.Rule != r.Rule || (got.Score == nil) != (r.Score == nil) {
			t.Fatalf("Lookup(%q) = %#v, %v; want %#v", id, got, err, r)
		}
		if r.Score != nil && math.Float64bits(*got.Score) != math.Float64bits(*r.Score) {
			t.Fatalf("Lookup(%q) changed score bits", id)
		}
	}
}

func full(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, ev.ErrFullSuite) {
		t.Fatalf("expected ErrFullSuite, got %v", err)
	}
}

func TestReopen(t *testing.T) {
	dir := t.TempDir()
	s := openTest(t, dir)
	batch := fixture(math.SmallestNonzeroFloat64)
	if err := s.Save(decision, ids, batch); err != nil {
		t.Fatal(err)
	}
	reopened := openTest(t, dir)
	check(t, reopened, batch)
	if err := reopened.Save(decision, []ev.TestID{ids[3], ids[2], ids[1], ids[0]}, batch); err != nil {
		t.Fatal(err)
	}
	changed := fixture(math.SmallestNonzeroFloat64)
	changed[ids[1]] = changed[ids[2]]
	full(t, reopened.Save(decision, ids, changed))
	check(t, reopened, batch)
}

func TestConflict(t *testing.T) {
	dir := t.TempDir()
	start := make(chan struct{})
	type result struct {
		index int
		err   error
	}
	done := make(chan result, 2)
	batches := []map[ev.TestID]ev.Reason{fixture(0.125), fixture(0.875)}
	batches[1][ids[0]] = batches[1][ids[2]]
	for i := range batches {
		s := openTest(t, dir)
		go func() {
			<-start
			done <- result{i, s.Save(decision, ids, batches[i])}
		}()
	}
	close(start)
	a, b := <-done, <-done
	if a.err != nil {
		a, b = b, a
	}
	if a.err != nil {
		t.Fatal(a.err)
	}
	full(t, b.err)
	for range 3 {
		check(t, openTest(t, dir), batches[a.index])
	}
}

func TestInterruptedSave(t *testing.T) {
	for _, published := range []bool{false, true} {
		name := "before-link"
		if published {
			name = "after-link-before-ack"
		}
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			batch := fixture(0.25)
			s := openTest(t, dir)
			interrupted := false
			s.checkpoint = func(after bool) error {
				if after == published {
					interrupted = true
					return errors.New("synthetic interruption")
				}
				return nil
			}
			full(t, s.Save(decision, ids, batch))
			if !interrupted {
				t.Fatal("checkpoint not reached")
			}
			reopened := openTest(t, dir)
			if published {
				check(t, reopened, batch)
			} else {
				for _, id := range ids {
					_, err := reopened.Lookup(decision, id)
					full(t, err)
				}
			}
			if err := reopened.Save(decision, ids, batch); err != nil {
				t.Fatal(err)
			}
			check(t, openTest(t, dir), batch)
		})
	}
}

func TestInvalidMissingAndCorrupt(t *testing.T) {
	s := openTest(t, t.TempDir())
	batch := fixture(0.5)
	full(t, s.Save(decision, ids[:2], batch))
	_, err := s.Lookup(decision, ids[0])
	full(t, err)
	if err := s.Save(decision, ids, batch); err != nil {
		t.Fatal(err)
	}
	_, err = s.Lookup(decision, "absent")
	full(t, err)
	path := s.path(decision)
	record, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	record[len(record)-1] ^= 1
	for _, damaged := range [][]byte{record, {}} {
		if err := os.WriteFile(path, damaged, 0600); err != nil {
			t.Fatal(err)
		}
		for _, id := range ids {
			_, err := s.Lookup(decision, id)
			full(t, err)
		}
		full(t, s.Save(decision, ids, batch))
	}
}

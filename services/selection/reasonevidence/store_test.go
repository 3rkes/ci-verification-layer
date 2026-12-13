package reasonevidence

import (
	"errors"
	"math"
	"strings"
	"testing"
)

func scored(n float64) Reason { return Reason{Rule: ModelScore, Score: &n} }

var outside = Reason{Rule: OutsideGraph}

func requireFallback(t *testing.T, err error) {
	t.Helper()
	if !errors.Is(err, ErrFullSuite) {
		t.Fatalf("expected full suite, got %v", err)
	}
}
func TestCompleteDecision(t *testing.T) {
	var store Memory
	ids := []TestID{"a", "b"}
	score := math.Nextafter(.125, 1)
	reasons := map[TestID]Reason{"a": outside, "b": scored(score)}
	if err := store.Save("d", ids, reasons); err != nil {
		t.Fatal(err)
	}
	if err := store.Save("d", []TestID{"b", "a"}, reasons); err != nil {
		t.Fatal(err)
	}
	*reasons["b"].Score = 0
	requireFallback(t, store.Save("d", ids, reasons))
	requireFallback(t, store.Save("d", ids[:1], map[TestID]Reason{"a": outside}))
	requireFallback(t, store.Save("d", []TestID{"a", "c"}, map[TestID]Reason{"a": outside, "c": outside}))
	for i := 0; i < 2; i++ {
		r, err := store.Lookup("d", "b")
		if err != nil || r.Rule != ModelScore || r.Score == nil || *r.Score != score {
			t.Fatalf("model lookup: %+v %v", r, err)
		}
		*r.Score = 1
	}
	if r, err := store.Lookup("d", "a"); err != nil || r != outside {
		t.Fatalf("rule lookup: %+v %v", r, err)
	}
	_, err := store.Lookup("d", "c")
	requireFallback(t, err)
	_, err = store.Lookup("different", "a")
	requireFallback(t, err)
	if err := store.Save("different", ids, reasons); err != nil {
		t.Fatal(err)
	}
}
func TestInvalidBatchIsNeverPartiallyPublished(t *testing.T) {
	check := func(d DecisionID, ids []TestID, rs map[TestID]Reason) {
		t.Helper()
		var m Memory
		requireFallback(t, m.Save(d, ids, rs))
		for id := range rs {
			_, err := m.Lookup(d, id)
			requireFallback(t, err)
		}
		if err := m.Save("d", []TestID{"a"}, map[TestID]Reason{"a": outside}); err != nil {
			t.Fatal(err)
		}
	}
	ids := []TestID{"a", "b"}
	for _, bad := range []Reason{{}, {Rule: " "}, {Rule: "unknown"}, {Rule: ModelScore}, {Rule: OutsideGraph, Score: scored(0).Score}, scored(math.NaN()), scored(math.Inf(1)), scored(math.Inf(-1)), scored(-.01), scored(1.01)} {
		check("d", ids, map[TestID]Reason{"a": outside, "b": bad})
	}
	check("d", ids, map[TestID]Reason{"a": outside})
	check("d", ids, map[TestID]Reason{"a": outside, "c": outside})
	check("d", []TestID{"a", "a"}, map[TestID]Reason{"a": outside, "b": outside})
	for _, bad := range []string{"", "  ", "a\x00b", "x\x7f", strings.Repeat("x", 1025), string([]byte{255})} {
		check(DecisionID(bad), []TestID{"a"}, map[TestID]Reason{"a": outside})
		check("d", []TestID{"a", TestID(bad)}, map[TestID]Reason{"a": outside, TestID(bad): outside})
	}
}
func TestCompetingBatches(t *testing.T) {
	var store Memory
	ids := []TestID{"a", "b"}
	type result struct {
		score float64
		err   error
	}
	const n = 32
	start := make(chan struct{})
	results := make(chan result, n)
	for i := 0; i < n; i++ {
		score := float64(i % 2)
		go func() {
			<-start
			results <- result{score, store.Save("d", ids, map[TestID]Reason{"a": scored(score), "b": scored(score)})}
		}()
	}
	close(start)
	first := <-results
	winner, err := store.Lookup("d", "a")
	if err != nil || winner.Score == nil {
		t.Fatal(winner, err)
	}
	check := func(r result) {
		if r.score == *winner.Score {
			if r.err != nil {
				t.Fatal(r.err)
			}
		} else {
			requireFallback(t, r.err)
		}
	}
	check(first)
	for i := 1; i < n; i++ {
		check(<-results)
	}
	second, err := store.Lookup("d", "b")
	if err != nil || second.Score == nil || *second.Score != *winner.Score {
		t.Fatal("mixed batch", second, err)
	}
}

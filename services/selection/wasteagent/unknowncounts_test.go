package wasteagent

import (
	"slices"
	"testing"
)

func TestCountUnknownsPartition(t *testing.T) {
	ids := []string{"absent", "unsupported", "mixed", "both", "known"}
	records := []Delivery{
		{"unsupported", "other"},
		{"mixed", "human"}, {"mixed", "agent"},
		{"both", "other"}, {"both", "agent"}, {"both", "human"},
		{"known", "human"},
		{"foreign", "other"}, {"foreign", "other"},
	}
	want := UnknownCounts{
		RosterCounts: RosterCounts{Total: 5, Human: 1, Unknown: 4, Unmatched: 2},
		Absent:       1, UnsupportedOnly: 1, MixedOnly: 1, MixedAndUnsupported: 1,
	}
	if got, err := CountUnknowns(ids, records); err != nil || got != want {
		t.Fatalf("got %+v, %v, want %+v", got, err, want)
	}
}

func TestCountUnknownsOrderAndUnchangedInputs(t *testing.T) {
	ids := []string{"x", "X"}
	records := []Delivery{
		{"x", "human"}, {"X", "agent"}, {"x", "agent"},
		{"x", "agent"}, {"X", "agent"}, {"x", "other"}, {"x", "other"},
	}
	want := UnknownCounts{RosterCounts: RosterCounts{Total: 2, Agent: 1, Unknown: 1}, MixedAndUnsupported: 1}
	for range 2 {
		for range 2 {
			beforeIDs, beforeRecords := slices.Clone(ids), slices.Clone(records)
			got, err := CountUnknowns(ids, records)
			if !slices.Equal(ids, beforeIDs) || !slices.Equal(records, beforeRecords) {
				t.Fatal("inputs mutated")
			}
			if err != nil || got != want {
				t.Fatalf("got %+v, %v, want %+v", got, err, want)
			}
			slices.Reverse(records)
		}
		slices.Reverse(ids)
	}
}

func TestCountUnknownsEmptyRoster(t *testing.T) {
	got, err := CountUnknowns(nil, []Delivery{{"a", "human"}})
	if err != nil || got != (UnknownCounts{RosterCounts: RosterCounts{Unmatched: 1}}) {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestCountUnknownsInvalidRoster(t *testing.T) {
	for _, ids := range [][]string{{"a", "a"}, {"a", " "}, {"a", ""}} {
		got, err := CountUnknowns(ids, []Delivery{{"a", "other"}, {"b", "human"}})
		if err == nil || got != (UnknownCounts{}) {
			t.Fatalf("ids %q: got %+v, %v", ids, got, err)
		}
	}
}

func TestCountUnknownsReconcilesGeneratedInputs(t *testing.T) {
	ids := []string{"a", "b"}
	// Each bit includes one delivery. Duplicate agent entries exercise redelivery.
	var pool []Delivery
	for _, id := range []string{"a", "b", "foreign"} {
		for _, token := range []string{"human", "agent", "agent", "?"} {
			pool = append(pool, Delivery{id, token})
		}
	}
	for mask := 0; mask < 1<<len(pool); mask++ {
		var records []Delivery
		for i, d := range pool {
			if mask&(1<<i) != 0 {
				records = append(records, d)
			}
		}
		totals, err := CountRoster(ids, records)
		if err != nil {
			t.Fatal(err)
		}
		got, err := CountUnknowns(ids, records)
		sum := got.Absent + got.UnsupportedOnly + got.MixedOnly + got.MixedAndUnsupported
		if err != nil || got.RosterCounts != totals || sum != totals.Unknown {
			t.Fatalf("mask %d: got %+v, %v, roster %+v", mask, got, err, totals)
		}
	}
}

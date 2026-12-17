package wasteagent

import (
	"math/bits"
	"reflect"
	"slices"
	"testing"
)

func TestAgentShareBounds(t *testing.T) {
	for _, tc := range []struct {
		name                    string
		ids                     []string
		deliveries              []Delivery
		lower, upper, unmatched int
	}{
		{"Mixed", []string{"a", "b", "c", "d"}, []Delivery{{"a", "agent"}, {"b", "human"}, {"c", "agent"}, {"c", "human"}}, 1, 3, 0},
		{"AllHuman", []string{"a", "b"}, []Delivery{{"a", "human"}, {"b", "human"}}, 0, 0, 0},
		{"AllUnknown", []string{"a", "b"}, nil, 0, 2, 0},
		{"Foreign", []string{"a"}, []Delivery{{"x", "agent"}, {"x", "agent"}, {"a", "human"}}, 0, 0, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := AgentShareBounds(tc.ids, tc.deliveries)
			if err != nil || got.Total != len(tc.ids) || got.Unmatched != tc.unmatched || got.Lower == nil || got.Upper == nil {
				t.Fatalf("unexpected result %+v, error %v", got, err)
			}
			if *got.Lower != tc.lower || *got.Upper != tc.upper {
				t.Fatalf("got [%d,%d], want [%d,%d]", *got.Lower, *got.Upper, tc.lower, tc.upper)
			}
		})
	}
}

func TestAgentShareBoundsEmpty(t *testing.T) {
	for _, ds := range [][]Delivery{nil, {{"outside", "agent"}}} {
		got, err := AgentShareBounds(nil, ds)
		if err != nil || got != (ShareBounds{RosterCounts: RosterCounts{Unmatched: len(ds)}}) {
			t.Fatalf("empty roster returned %+v, %v", got, err)
		}
	}
}

func TestAgentShareBoundsInvalidRoster(t *testing.T) {
	for name, ids := range map[string][]string{"Duplicate": {"a", "a"}, "Blank": {"a", " \t"}} {
		t.Run(name, func(t *testing.T) {
			_, want := CountRoster(ids, nil)
			got, err := AgentShareBounds(ids, nil)
			if err == nil || err.Error() != want.Error() || got != (ShareBounds{}) {
				t.Fatalf("invalid roster returned %+v, %v", got, err)
			}
		})
	}
}

func TestAgentShareBoundsOrderAndUnchangedInputs(t *testing.T) {
	ids := []string{"b", "a", "c"}
	ds := []Delivery{{"b", "human"}, {"a", "agent"}, {"b", "agent"}, {"x", "human"}}
	check := func() ShareBounds {
		t.Helper()
		beforeIDs, beforeDS := slices.Clone(ids), slices.Clone(ds)
		got, err := AgentShareBounds(ids, ds)
		if err != nil || !slices.Equal(ids, beforeIDs) || !slices.Equal(ds, beforeDS) {
			t.Fatalf("inputs changed or error %v", err)
		}
		return got
	}
	want := check()
	slices.Reverse(ids)
	if !reflect.DeepEqual(check(), want) {
		t.Fatal("roster order affected bounds")
	}
	slices.Reverse(ds)
	if !reflect.DeepEqual(check(), want) {
		t.Fatal("delivery order affected bounds")
	}
}

func TestAgentShareBoundsEveryAssignment(t *testing.T) {
	ids := []string{"a", "b", "c", "d", "e"}
	// Enumerate every human, agent or missing record for each roster.
	for n, patterns := 1, 3; n <= len(ids); n, patterns = n+1, patterns*3 {
		for pattern := 0; pattern < patterns; pattern++ {
			var ds []Delivery
			states := pattern
			known, unknown := 0, 0
			for i, id := range ids[:n] {
				switch states % 3 {
				case 0:
					ds = append(ds, Delivery{id, "human"})
				case 1:
					ds = append(ds, Delivery{id, "agent"})
					known |= 1 << i
				case 2:
					unknown |= 1 << i
				}
				states /= 3
			}
			lo, hi := n, 0
			for assignment := 0; assignment < 1<<n; assignment++ {
				if assignment&^unknown != 0 {
					continue
				}
				agents := bits.OnesCount(uint(known | assignment))
				lo, hi = min(lo, agents), max(hi, agents)
			}
			got, err := AgentShareBounds(ids[:n], ds)
			if err != nil || got.Total != n || got.Lower == nil || got.Upper == nil || *got.Lower != lo || *got.Upper != hi {
				t.Fatalf("size %d pattern %d: got %+v, %v, want [%d,%d]", n, pattern, got, err, lo, hi)
			}
		}
	}
}

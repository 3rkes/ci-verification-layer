package wasteagent

import (
	"slices"
	"testing"
)

func TestCountRoster(t *testing.T) {
	ids := []string{"a", "b", "c", "missing"}
	deliveries := []Delivery{
		{"a", "agent"}, {"b", "human"}, {"c", "human"},
		{"a", "agent"}, {"c", "agent"},
	}
	want := RosterCounts{Total: 4, Agent: 1, Human: 1, Unknown: 2}
	check := func(t *testing.T, input []Delivery, expected RosterCounts) {
		t.Helper()
		got, err := CountRoster(ids, input)
		if err != nil || got != expected {
			t.Fatalf("CountRoster = %+v, %v, want %+v, nil", got, err, expected)
		}
	}
	t.Run("repeated_agent_human_dissent_and_missing", func(t *testing.T) {
		check(t, deliveries, want)
	})
	withForeign := append(deliveries, Delivery{"other", "human"}, Delivery{"other", "agent"})
	want.Unmatched = 2
	t.Run("foreign_deliveries_count_separately", func(t *testing.T) {
		check(t, withForeign, want)
	})
	t.Run("shuffled_deliveries", func(t *testing.T) {
		shuffled := slices.Clone(withForeign)
		slices.Reverse(shuffled)
		check(t, shuffled, want)
	})
}

func TestCountRosterRejectsInvalidIDs(t *testing.T) {
	for name, id := range map[string]string{"blank": "", "whitespace": " \t", "duplicate": "a"} {
		t.Run(name, func(t *testing.T) {
			got, err := CountRoster([]string{"a", "b", id}, []Delivery{{"a", "agent"}, {"other", "human"}})
			if err == nil || got != (RosterCounts{}) {
				t.Fatalf("expected zero counts and error, got %+v, %v", got, err)
			}
		})
	}
}

package wasteagent

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestCountRosterPages(t *testing.T) {
	first := RosterPage{[]string{"A", "B"}, []Delivery{
		{"A", "agent"}, {"B", "agent"}, {"C", "human"}, {"other", "human"}, {"other", "agent"},
	}}
	second := RosterPage{[]string{"B", "C"}, []Delivery{{"B", "human"}}}
	want := RosterPageCounts{RosterCounts{Total: 3, Agent: 1, Human: 1, Unknown: 1, Unmatched: 2}, 1}
	check := func(t *testing.T, pages []RosterPage, expected RosterPageCounts) {
		t.Helper()
		before := slices.Clone(pages)
		for i, p := range pages {
			before[i] = RosterPage{slices.Clone(p.IDs), slices.Clone(p.Deliveries)}
		}
		got, err := CountRosterPages(pages)
		if err != nil || got != expected {
			t.Fatalf("got %+v, %v, want %+v, nil", got, err, expected)
		}
		if !reflect.DeepEqual(pages, before) {
			t.Fatal("changed input pages")
		}
	}
	t.Run("overlap_conflict_global_match_and_foreign", func(t *testing.T) {
		check(t, []RosterPage{first, second}, want)
	})
	t.Run("permutations_preserve_inputs", func(t *testing.T) {
		check(t, []RosterPage{second, first}, want)
		reversed := RosterPage{slices.Clone(first.IDs), slices.Clone(first.Deliveries)}
		slices.Reverse(reversed.IDs)
		slices.Reverse(reversed.Deliveries)
		check(t, []RosterPage{reversed, {}, second}, want)
	})
	t.Run("replay_preserves_categories", func(t *testing.T) {
		expected := want
		expected.ExcessAppearances += 2
		expected.Unmatched += 2
		check(t, []RosterPage{first, second, first}, expected)
	})
	t.Run("empty_pages", func(t *testing.T) {
		check(t, nil, RosterPageCounts{})
		check(t, []RosterPage{{}, {}}, RosterPageCounts{})
	})
	t.Run("case_sensitive_ids", func(t *testing.T) {
		check(t, []RosterPage{{IDs: []string{"A"}}, {[]string{"a"}, []Delivery{{"a", "human"}}}}, RosterPageCounts{RosterCounts{Total: 2, Human: 1, Unknown: 1}, 0})
	})
}

func TestCountRosterPagesInvalid(t *testing.T) {
	for name, id := range map[string]string{"duplicate": "A", "blank": "", "whitespace": " \t"} {
		t.Run(name, func(t *testing.T) {
			got, err := CountRosterPages([]RosterPage{
				{[]string{"A"}, []Delivery{{"A", "agent"}, {"other", "human"}}},
				{IDs: []string{"A"}},
				{IDs: []string{"A", id}},
			})
			if err == nil || got != (RosterPageCounts{}) {
				t.Fatalf("got %+v, %v, want zero and error", got, err)
			}
		})
	}
}

func checkPageDetails(t *testing.T, pages []RosterPage, want RosterPageDetails) {
	t.Helper()
	before := slices.Clone(pages)
	for i, page := range pages {
		before[i] = RosterPage{slices.Clone(page.IDs), slices.Clone(page.Deliveries)}
	}
	got, err := CountRosterPagesDetailed(pages)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("details = %+v, %v, want %+v", got, err, want)
	}
	if !reflect.DeepEqual(before, pages) {
		t.Fatal("detailed count mutated pages")
	}
	counts, err := CountRosterPages(pages)
	if err != nil || counts != (RosterPageCounts{want.RosterCounts, want.ExcessAppearances}) {
		t.Fatalf("projection = %+v, %v", counts, err)
	}
}

func TestRosterPagesDetailedOverlap(t *testing.T) {
	first := RosterPage{[]string{"A", "B"}, []Delivery{{"A", "agent"}, {"B", "agent"}}}
	second := RosterPage{[]string{"B", "C"}, []Delivery{{"B", "human"}}}
	counts := RosterCounts{Total: 3, Agent: 1, Unknown: 2}
	lower, upper := 1, 3
	want := RosterPageDetails{
		ShareBounds:       ShareBounds{counts, &lower, &upper},
		Unknowns:          UnknownCounts{RosterCounts: counts, Absent: 1, MixedOnly: 1},
		ExcessAppearances: 1,
	}
	checkPageDetails(t, []RosterPage{first, second}, want)
	checkPageDetails(t, []RosterPage{second, first}, want)
}

func TestRosterPagesDetailedCrossPageHumanAndUnmatched(t *testing.T) {
	first := RosterPage{[]string{"A", "B"}, []Delivery{{"A", "agent"}, {"B", "agent"}, {"C", "human"}, {"outside", "agent"}, {"outside", "human"}}}
	second := RosterPage{[]string{"B", "C"}, []Delivery{{"B", "human"}}}
	counts := RosterCounts{Total: 3, Agent: 1, Human: 1, Unknown: 1, Unmatched: 2}
	lower, upper := 1, 2
	want := RosterPageDetails{
		ShareBounds:       ShareBounds{counts, &lower, &upper},
		Unknowns:          UnknownCounts{RosterCounts: counts, MixedOnly: 1},
		ExcessAppearances: 1,
	}
	checkPageDetails(t, []RosterPage{first, second}, want)
	slices.Reverse(first.IDs)
	slices.Reverse(first.Deliveries)
	checkPageDetails(t, []RosterPage{second, first}, want)
}

func TestRosterPagesDetailedEmpty(t *testing.T) {
	checkPageDetails(t, nil, RosterPageDetails{})
	counts := RosterCounts{Unmatched: 1}
	checkPageDetails(t, []RosterPage{{Deliveries: []Delivery{{"outside", "agent"}}}}, RosterPageDetails{
		ShareBounds: ShareBounds{RosterCounts: counts},
		Unknowns:    UnknownCounts{RosterCounts: counts},
	})
}

func TestRosterPagesDetailedDuplicateIsAtomic(t *testing.T) {
	const id = "private-change"
	pages := []RosterPage{{[]string{id}, []Delivery{{id, "agent"}}}, {IDs: []string{id, id}}}
	got, err := CountRosterPagesDetailed(pages)
	if err == nil || got != (RosterPageDetails{}) {
		t.Fatal("expected zero details and error")
	}
	if strings.Contains(err.Error(), id) {
		t.Fatal("diagnostic exposed identifier")
	}
}

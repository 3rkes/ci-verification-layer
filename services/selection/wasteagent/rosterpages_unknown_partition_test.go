package wasteagent

import "testing"

func partitionPages1287() []RosterPage {
	return []RosterPage{
		{
			IDs: []string{"mixed", "absent", "both", "agent"},
			Deliveries: []Delivery{
				{"mixed", "human"}, {"both", "agent"}, {"human", "human"},
			},
		},
		{
			IDs: []string{"unsupported", "both", "mixed", "human"},
			Deliveries: []Delivery{
				{"both", "human"}, {"unsupported", "other"}, {"outside", "agent"},
				{"mixed", "agent"}, {"agent", "agent"},
			},
		},
		{
			IDs:        []string{"both", "absent", "unsupported"},
			Deliveries: []Delivery{{"unsupported", "other"}, {"both", "other"}},
		},
	}
}

func TestRosterPagesUnknownPartition1287(t *testing.T) {
	pages := partitionPages1287()
	counts := RosterCounts{Total: 6, Agent: 1, Human: 1, Unknown: 4, Unmatched: 1}
	lower, upper := 1, 5
	want := RosterPageDetails{
		ShareBounds: ShareBounds{counts, &lower, &upper},
		Unknowns: UnknownCounts{
			RosterCounts: counts,
			Absent:       1, MixedOnly: 1, UnsupportedOnly: 1, MixedAndUnsupported: 1,
		},
		// "both" appears three times. Three other IDs appear twice.
		ExcessAppearances: 5,
	}
	checkPageDetails(t, pages, want)
	checkPageDetails(t, []RosterPage{pages[2], pages[1], pages[0]}, want)
}

func TestRosterPagesInvalidLatePartition1287(t *testing.T) {
	pages := append(partitionPages1287(), RosterPage{IDs: []string{"both", "both"}})
	got, err := CountRosterPagesDetailed(pages)
	if err == nil || got != (RosterPageDetails{}) {
		t.Fatalf("got %+v, %v, want zero details and an error", got, err)
	}
}

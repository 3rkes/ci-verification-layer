package wasteagent

// RosterPage contains expected IDs and deliveries from one history page.
type RosterPage struct {
	IDs        []string
	Deliveries []Delivery
}

// RosterPageCounts counts each expected change once, tracking extra appearances.
type RosterPageCounts struct {
	RosterCounts
	ExcessAppearances int
}

// CountRosterPages requires pages from one repository and report window.
// Deliveries can match an expected ID on any page.
func CountRosterPages(pages []RosterPage) (RosterPageCounts, error) {
	details, err := CountRosterPagesDetailed(pages)
	return RosterPageCounts{RosterCounts: details.RosterCounts, ExcessAppearances: details.ExcessAppearances}, err
}

// RosterPageDetails reports exact share bounds and explains each unknown
// once across the entire roster. Excess appearances do not increase Total.
type RosterPageDetails struct {
	ShareBounds
	Unknowns          UnknownCounts
	ExcessAppearances int
}

// CountRosterPagesDetailed validates each page independently, then matches
// all deliveries against the union of expected IDs in one report window.
func CountRosterPagesDetailed(pages []RosterPage) (RosterPageDetails, error) {
	seen := make(map[string]bool)
	var ids []string
	var deliveries []Delivery
	var excess int
	for _, page := range pages {
		// Validate before deduplication so overlap cannot mask an invalid roster.
		if _, err := CountRoster(page.IDs, nil); err != nil {
			return RosterPageDetails{}, err
		}
		for _, id := range page.IDs {
			if seen[id] {
				excess++
				continue
			}
			seen[id] = true
			ids = append(ids, id)
		}
		deliveries = append(deliveries, page.Deliveries...)
	}
	bounds, err := AgentShareBounds(ids, deliveries)
	if err != nil {
		return RosterPageDetails{}, err
	}
	unknowns, err := CountUnknowns(ids, deliveries)
	if err != nil {
		return RosterPageDetails{}, err
	}
	return RosterPageDetails{ShareBounds: bounds, Unknowns: unknowns, ExcessAppearances: excess}, nil
}

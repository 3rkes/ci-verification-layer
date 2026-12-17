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
	seen := make(map[string]bool)
	var ids []string
	var deliveries []Delivery
	var excess int
	for _, page := range pages {
		// Validate before deduplication so overlap cannot mask an invalid roster.
		if _, err := CountRoster(page.IDs, nil); err != nil {
			return RosterPageCounts{}, err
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
	counts, err := CountRoster(ids, deliveries)
	if err != nil {
		return RosterPageCounts{}, err
	}
	return RosterPageCounts{RosterCounts: counts, ExcessAppearances: excess}, nil
}

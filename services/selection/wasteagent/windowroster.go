package wasteagent

// WindowRoster keeps the original page evidence in Observed. Total, Missing,
// Lower and Upper describe the expected window. Unexpected counts distinct
// observed IDs outside it. A nil expected roster leaves all five counts nil.
type WindowRoster struct {
	WindowShare
	Unexpected *int
}

// ReconcileWindowRoster compares exact IDs in one repository and window.
// Only changes on both rosters can establish provenance. An explicit empty
// expected roster has zero total and no defined share.
func ReconcileWindowRoster(pages []RosterPage, expected []string) (WindowRoster, error) {
	observed, err := CountRosterPagesDetailed(pages)
	if err != nil {
		return WindowRoster{}, err
	}
	if expected == nil {
		return WindowRoster{WindowShare: WindowShare{Observed: observed}}, nil
	}
	if _, err := CountRoster(expected, nil); err != nil {
		return WindowRoster{}, err
	}

	seen := make(map[string]bool, observed.Total)
	var matched RosterPage
	for _, page := range pages {
		for _, id := range page.IDs {
			seen[id] = true
		}
		matched.Deliveries = append(matched.Deliveries, page.Deliveries...)
	}
	for _, id := range expected {
		if seen[id] {
			matched.IDs = append(matched.IDs, id)
		}
	}

	// Missing IDs widen the bounds even if a delivery names one of them.
	total := len(expected)
	share, err := BoundWindowShare([]RosterPage{matched}, &total)
	if err != nil {
		return WindowRoster{}, err
	}
	unexpected := observed.Total - len(matched.IDs)
	share.Observed = observed
	return WindowRoster{WindowShare: share, Unexpected: &unexpected}, nil
}

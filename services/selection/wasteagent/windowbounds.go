package wasteagent

import "errors"

// WindowShare keeps observed roster evidence separate from whole-window
// counts. Missing counts distinct changes absent from the roster. Lower
// and Upper are exact agent-share numerators over Total. All four pointers
// are nil without a known total. A zero total has nil numerators.
type WindowShare struct {
	Observed       RosterPageDetails
	Total, Missing *int
	Lower, Upper   *int
}

// BoundWindowShare accepts an optional independently known count of distinct
// changes in the same repository and window as pages. Unmatched deliveries
// cannot establish provenance for changes absent from the roster.
func BoundWindowShare(pages []RosterPage, total *int) (WindowShare, error) {
	observed, err := CountRosterPagesDetailed(pages)
	if err != nil {
		return WindowShare{}, err
	}
	result := WindowShare{Observed: observed}
	if total == nil {
		return result, nil
	}
	n := *total
	if n < observed.Total {
		return WindowShare{}, errors.New("window total below observed change count")
	}
	missing := n - observed.Total
	result.Total, result.Missing = &n, &missing
	if n > 0 {
		lower, upper := observed.Agent, n-observed.Human
		result.Lower, result.Upper = &lower, &upper
	}
	return result, nil
}

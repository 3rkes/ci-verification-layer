package wasteagent

// UnknownCounts partitions RosterCounts.Unknown by reason, once per expected change.
type UnknownCounts struct {
	RosterCounts
	Absent, UnsupportedOnly, MixedOnly, MixedAndUnsupported int
}

// CountUnknowns explains roster totals without retaining identifiers or records.
// Invalid rosters return zero counts and the CountRoster error.
func CountUnknowns(ids []string, deliveries []Delivery) (UnknownCounts, error) {
	totals, err := CountRoster(ids, deliveries)
	if err != nil {
		return UnknownCounts{}, err
	}
	counts := UnknownCounts{RosterCounts: totals}
	groups := make(map[string][]string, len(ids))
	for _, id := range ids {
		groups[id] = nil
	}
	for _, d := range deliveries {
		if records, expected := groups[d.ChangeID]; expected {
			groups[d.ChangeID] = append(records, d.Provenance)
		}
	}
	for _, records := range groups {
		d := Diagnose(records)
		switch {
		case d.NoRecords:
			counts.Absent++
		case d.MixedCategories && d.UnsupportedToken:
			counts.MixedAndUnsupported++
		case d.MixedCategories:
			counts.MixedOnly++
		case d.UnsupportedToken:
			counts.UnsupportedOnly++
		}
	}
	return counts, nil
}

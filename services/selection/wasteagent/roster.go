package wasteagent

import (
	"errors"
	"strings"
)

// Delivery records explicit provenance for one change.
type Delivery struct {
	ChangeID   string
	Provenance string
}

// RosterCounts counts expected changes once and unmatched deliveries individually.
type RosterCounts struct {
	Total, Agent, Human, Unknown int
	Unmatched                    int
}

// CountRoster groups deliveries by exact change ID. Invalid rosters return zero counts.
func CountRoster(ids []string, deliveries []Delivery) (RosterCounts, error) {
	groups := make(map[string][]string, len(ids))
	for _, id := range ids {
		if strings.TrimSpace(id) == "" {
			return RosterCounts{}, errors.New("blank roster ID")
		}
		if _, exists := groups[id]; exists {
			return RosterCounts{}, errors.New("duplicate roster ID")
		}
		groups[id] = nil
	}

	counts := RosterCounts{Total: len(ids)}
	for _, d := range deliveries {
		records, expected := groups[d.ChangeID]
		if !expected {
			counts.Unmatched++
			continue
		}
		groups[d.ChangeID] = append(records, d.Provenance)
	}
	for _, records := range groups {
		switch Classify(records) {
		case "agent":
			counts.Agent++
		case "human":
			counts.Human++
		default:
			counts.Unknown++
		}
	}
	return counts, nil
}

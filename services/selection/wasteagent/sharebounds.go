package wasteagent

// ShareBounds holds agent-share numerators over Total. Both are nil for
// an empty roster. Unmatched deliveries do not contribute to Total.
type ShareBounds struct {
	RosterCounts
	Lower, Upper *int
}

// AgentShareBounds considers only the supplied roster, without assuming
// it covers a complete reporting window. Each unknown may be human or agent.
func AgentShareBounds(ids []string, deliveries []Delivery) (ShareBounds, error) {
	counts, err := CountRoster(ids, deliveries)
	if err != nil {
		return ShareBounds{}, err
	}
	result := ShareBounds{RosterCounts: counts}
	if counts.Total > 0 {
		lower, upper := counts.Agent, counts.Agent+counts.Unknown
		result.Lower, result.Upper = &lower, &upper
	}
	return result, nil
}

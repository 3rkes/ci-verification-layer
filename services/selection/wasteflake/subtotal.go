package wasteflake

// SubtotalStatus describes KnownFlakyMS independently of report completeness.
type SubtotalStatus string

const (
	SubtotalMeasured    SubtotalStatus = "measured"
	SubtotalUnavailable SubtotalStatus = "unavailable"
	SubtotalOverflow    SubtotalStatus = "overflow"
)

// AttributeWithSubtotalStatus returns Attribute's report and the status of its subtotal.
// The same single-job input requirements as Attribute apply.
func AttributeWithSubtotalStatus(events []Observation, classifications map[Key]string) (Report, SubtotalStatus) {
	r := Attribute(events, classifications)
	if r.KnownFlakyMS != nil {
		return r, SubtotalMeasured
	}
	// Attribute retains all entries before summing. A nil subtotal despite
	// any eligible measurement means the sum overflowed.
	for k, entry := range r.Entries {
		if len(entry.Observations) != 1 || classifications[k] != "flaky" {
			continue
		}
		if ms := entry.Observations[0].DurationMS; ms != nil && *ms >= 0 {
			return r, SubtotalOverflow
		}
	}
	return r, SubtotalUnavailable
}

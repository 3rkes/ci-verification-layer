package wasteflake

// LabelJoin counts distinct keys, except MissingIdentityRows which counts
// individual observations that could not enter the ledger.
type LabelJoin struct {
	Matched, ObservationOnly, LabelOnly int
	MissingIdentityRows                 int
}

// ReconcileLabels compares key presence for one already-bound job.
// A match says nothing about label validity or eligibility for attribution.
func ReconcileLabels(report Report, classifications map[Key]string) LabelJoin {
	var matched int
	for key := range report.Entries {
		if _, ok := classifications[key]; ok {
			matched++
		}
	}
	return LabelJoin{
		Matched:             matched,
		ObservationOnly:     len(report.Entries) - matched,
		LabelOnly:           len(classifications) - matched,
		MissingIdentityRows: len(report.MissingIdentity),
	}
}

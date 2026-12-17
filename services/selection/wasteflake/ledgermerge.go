package wasteflake

// MergeLedgers combines unmodified Attribute reports for disjoint delivery
// batches from one already-bound job execution. Keys may overlap, deliveries
// must not. The caller must bind the final classifications to that same job.
// Never combine jobs here, since even identical keys can span matrix jobs.
func MergeLedgers(pages []Report, classifications map[Key]string) Report {
	var evidence []Observation
	for _, page := range pages {
		evidence = append(evidence, page.MissingIdentity...)
		for _, entry := range page.Entries {
			evidence = append(evidence, entry.Observations...)
		}
	}

	// Attribute snapshots each retained variant and finds cross-page repeats.
	// Repeats already compressed within pages affect only the delivery count.
	merged := Attribute(evidence, classifications)
	for _, page := range pages {
		for key, entry := range page.Entries {
			merged.Entries[key].Redeliveries += entry.Redeliveries
		}
	}
	return merged
}

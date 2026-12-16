package wasteflake

// Classification pairs an occurrence with an independently supplied label.
type Classification struct {
	Key   Key
	Label string
}

// ResolveClassifications returns unanimous labels for Attribute. The caller
// must scope all records to one job execution and capture.
func ResolveClassifications(records []Classification) map[Key]string {
	labels := make(map[Key]string)
	for _, record := range records {
		k := record.Key
		if k.Repo == "" || k.HeadSHA == "" || k.Runner == "" || k.RunID == "" ||
			k.RunAttemptID == "" || k.TestID == "" || k.TestAttempt < 1 {
			continue
		}
		prior, seen := labels[k]
		if (record.Label != "flaky" && record.Label != "non_flaky") || (seen && prior != record.Label) {
			// Keep an empty marker so later records cannot restore a disputed key.
			labels[k] = ""
			continue
		}
		labels[k] = record.Label
	}
	for k, label := range labels {
		if label == "" {
			delete(labels, k)
		}
	}
	return labels
}

package wasteflake

import "errors"

// InventoryCheck counts distinct keys except for Unidentified, which counts
// deliveries. When Available is false, only Unidentified is meaningful.
type InventoryCheck struct {
	Available                                             bool
	Matched, Conflicted, Absent, Unexpected, Unidentified int
}

// CheckInventory compares an independent roster with Attribute's report for
// the same pre-bound job. A nil roster is unavailable. A non-nil empty roster
// explicitly expects no occurrences. Timing and classification are irrelevant.
func CheckInventory(report Report, expected []Key) (InventoryCheck, error) {
	counts := InventoryCheck{Available: expected != nil, Unidentified: len(report.MissingIdentity)}
	if expected == nil {
		return counts, nil
	}
	seen := make(map[Key]struct{}, len(expected))
	for _, k := range expected {
		if k.Repo == "" || k.HeadSHA == "" || k.Runner == "" || k.RunID == "" || k.RunAttemptID == "" || k.TestID == "" || k.TestAttempt < 1 {
			return InventoryCheck{}, errors.New("invalid roster key")
		}
		if _, ok := seen[k]; ok {
			return InventoryCheck{}, errors.New("duplicate roster key")
		}
		seen[k] = struct{}{}
		entry, present := report.Entries[k]
		switch {
		case !present:
			counts.Absent++
		case len(entry.Observations) == 1:
			counts.Matched++
		default:
			counts.Conflicted++
		}
	}
	counts.Unexpected = len(report.Entries) - counts.Matched - counts.Conflicted
	return counts, nil
}

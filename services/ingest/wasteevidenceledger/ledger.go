// Package wasteevidenceledger classifies synthetic provider attempt summaries.
package wasteevidenceledger

// Attempt identifies one provider attempt within a provider-scoped run.
// Ordinal is one-based, with zero denoting absent evidence. Seconds is the
// duration of the entire attempt. Minute is retained only for audit.
type Attempt struct {
	RunID, AttemptID string
	Ordinal, Seconds int
	Minute           string
}

// Ledger retains distinct deliveries in their first observed order per bucket.
type Ledger struct {
	Original, Later, Unknown []Attempt
}

// Classify compares all evidence before assigning buckets, so a late conflict
// invalidates earlier claims. Only an identical summary can be replayed freely.
func Classify(deliveries []Attempt) Ledger {
	type identity struct{ run, attempt string }
	type position struct {
		run     string
		ordinal int
	}
	seen := make(map[Attempt]bool)
	identities := make(map[identity]int)
	positions := make(map[position]string)
	conflict := make(map[position]bool)
	var unique []Attempt
	for _, a := range deliveries {
		if seen[a] {
			continue
		}
		seen[a] = true
		unique = append(unique, a)
		identities[identity{a.RunID, a.AttemptID}]++
		if a.AttemptID == "" || a.Ordinal < 1 {
			continue
		}
		pos := position{a.RunID, a.Ordinal}
		if prior, ok := positions[pos]; ok && prior != a.AttemptID {
			conflict[pos] = true
		}
		positions[pos] = a.AttemptID
	}
	var result Ledger
	for _, a := range unique {
		switch {
		case a.RunID == "" || a.AttemptID == "" || a.Ordinal < 1 || a.Seconds < 0 ||
			identities[identity{a.RunID, a.AttemptID}] != 1 || conflict[position{a.RunID, a.Ordinal}]:
			result.Unknown = append(result.Unknown, a)
		case a.Ordinal == 1:
			result.Original = append(result.Original, a)
		default:
			result.Later = append(result.Later, a)
		}
	}
	return result
}

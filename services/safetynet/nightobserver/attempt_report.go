package nightobserver

import "github.com/3rkes/ci-verification-layer/api/adapter"

// AttemptReport lists every candidate in discovery order. Only FinalMisses
// is authoritative, and it is nil while evidence is outstanding.
type AttemptReport struct {
	Rows        []AttemptRow
	FinalMisses *int
}

// AttemptRow counts observed missed executions, including failed retries,
// and the distinct tests they affect. An empty row does not imply completion.
type AttemptRow struct {
	Attempt            adapter.Attempt
	Misses             []Miss
	ObservedExecutions int
	DistinctTests      int
}

// ReportAttempts returns an independent snapshot of a Poll receipt.
func ReportAttempts(r Receipt) AttemptReport {
	var report AttemptReport
	if r.FinalMisses != nil {
		total := *r.FinalMisses
		report.FinalMisses = &total
	}

	byAttempt := make(map[adapter.Attempt][]Miss)
	for _, group := range GroupObservedMisses(r) {
		byAttempt[group.Attempt] = group.Misses
	}
	for _, attempt := range r.Candidates {
		misses := byAttempt[attempt]
		tests := make(map[string]struct{})
		for _, miss := range misses {
			tests[miss.TestID] = struct{}{}
		}
		report.Rows = append(report.Rows, AttemptRow{
			Attempt:            attempt,
			Misses:             misses,
			ObservedExecutions: len(misses),
			DistinctTests:      len(tests),
		})
	}
	return report
}

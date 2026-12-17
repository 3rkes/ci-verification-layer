package wasteflake

import (
	"errors"
	"strings"
)

// JobScope identifies one matrix job execution. Key lacks JobID, so each
// batch must retain its own scope from the source of the evidence.
type JobScope struct {
	Repo, HeadSHA, RunID, RunAttemptID, JobID string
}

type JobEvents struct {
	Scope  JobScope
	Events []Observation
}

type JobClassifications struct {
	Scope  JobScope
	Labels map[Key]string
}

func (s JobScope) complete() bool {
	for _, field := range []string{s.Repo, s.HeadSHA, s.RunID, s.RunAttemptID, s.JobID} {
		if strings.TrimSpace(field) == "" {
			return false
		}
	}
	return true
}

func (s JobScope) matches(k Key) bool {
	return s.Repo == k.Repo && s.HeadSHA == k.HeadSHA &&
		s.RunID == k.RunID && s.RunAttemptID == k.RunAttemptID
}

// AttributeJob validates both batches before attributing any observations.
// Labels must already be resolved for this job, including any unused keys.
func AttributeJob(expected JobScope, events JobEvents, labels JobClassifications) (Report, error) {
	report, _, err := AttributeJobWithQuality(expected, events, labels)
	return report, err
}

// JobQuality summarizes evidence for one validated job without exposing identifiers.
type JobQuality struct {
	Subtotal    SubtotalStatus
	Join        LabelJoin
	Conflicts   ConflictCounts
	NeedsReview bool
}

// AttributeJobWithQuality validates both batches before producing a ledger and
// diagnostics. An unused label requires review even when the ledger is complete.
func AttributeJobWithQuality(expected JobScope, events JobEvents, labels JobClassifications) (Report, JobQuality, error) {
	if !expected.complete() || events.Scope != expected || labels.Scope != expected {
		return Report{}, JobQuality{}, errors.New("incomplete or mismatched job scope")
	}
	for _, event := range events.Events {
		if !expected.matches(event.Key) {
			return Report{}, JobQuality{}, errors.New("event outside job scope")
		}
	}
	for k := range labels.Labels {
		if !expected.matches(k) {
			return Report{}, JobQuality{}, errors.New("classification outside job scope")
		}
	}
	report, status := AttributeWithSubtotalStatus(events.Events, labels.Labels)
	join := ReconcileLabels(report, labels.Labels)
	conflicts := CountConflicts(report.Entries)
	return report, JobQuality{
		Subtotal:    status,
		Join:        join,
		Conflicts:   conflicts,
		NeedsReview: report.Incomplete || join.ObservationOnly > 0 || join.LabelOnly > 0 || conflicts.ConflictingKeys > 0,
	}, nil
}

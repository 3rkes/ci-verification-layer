// Package adapter defines the provider-neutral CI boundary used by selection,
// shadow reporting and the safety net. See docs/ci-adapter.md.
package adapter

import (
	"context"
	"encoding/json"
	"time"
)

type Change struct{ Repo, PR, BaseSHA, HeadSHA string }
type File struct{ Status, Path, OldPath string }
type Diff struct {
	Change   Change
	Complete bool
	Files    []File
}

// Usable reports whether a validated diff is eligible for selection.
// The caller supplies the original decision context, including its deadline.
func (d Diff) Usable(ctx context.Context, want Change, err error) bool {
	deadline, bounded := ctx.Deadline()
	return err == nil && bounded && time.Now().Before(deadline) && ctx.Err() == nil &&
		want.Repo != "" && want.PR != "" && want.BaseSHA != "" && want.HeadSHA != "" &&
		d.Complete && d.Change == want && d.Files != nil
}

type Decision struct {
	Change                          Change
	Runner, InventoryID, DecisionID string
}
type Summary struct {
	Decision                            Decision
	Selected, Inventory, ObservedMisses uint64
	ComparisonComplete                  bool
}
type Target struct {
	Repo, HeadSHA, Runner string
	Start, End            time.Time
}
type Attempt struct{ Repo, HeadSHA, Runner, RunID, RunAttemptID string }
type Observation struct {
	// Nil until a qualifying customer-scheduled attempt has been observed.
	Attempt *Attempt
}
type Results struct {
	Attempt Attempt
	// Complete requires terminal full-suite evidence for the expected inventory.
	Complete bool
	// Each element is one validated test-events.v1 document.
	Events []json.RawMessage
}
type Inventory struct {
	Decision Decision
	TestIDs  []string
}

type CI interface {
	ReadDiff(context.Context, Change) (Diff, error)
	ReportCheckSummary(context.Context, Summary) error
	ObserveFullRun(context.Context, Target) (Observation, error)
	ReadRunResults(context.Context, Attempt, Inventory) (Results, error)
}

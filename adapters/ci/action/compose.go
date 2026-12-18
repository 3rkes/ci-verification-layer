// Package action assembles independently supplied CI capabilities for offline fixtures.
package action

import (
	"context"
	"errors"

	"github.com/3rkes/ci-verification-layer/api/adapter"
)

type DiffReader interface {
	ReadDiff(context.Context, adapter.Change) (adapter.Diff, error)
}

type CheckReporter interface {
	ReportCheckSummary(context.Context, adapter.Summary) error
}

type HistoryReader interface {
	ObserveFullRun(context.Context, adapter.Target) (adapter.Observation, error)
	ReadRunResults(context.Context, adapter.Attempt, adapter.Inventory) (adapter.Results, error)
}

type fixtureCI struct {
	DiffReader
	CheckReporter
	HistoryReader
}

// ComposeFixture forwards calls, including the caller's original context, to
// the supplied fixture components. It provides no network or dispatch client.
func ComposeFixture(diff DiffReader, checks CheckReporter, history HistoryReader) (adapter.CI, error) {
	if diff == nil || checks == nil || history == nil {
		return nil, errors.New("fixture requires diff, check and history components")
	}
	return fixtureCI{diff, checks, history}, nil
}

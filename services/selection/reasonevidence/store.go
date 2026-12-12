// Package reasonevidence preserves selection.v1 skip reasons in memory.
package reasonevidence

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"strings"
	"sync"
	"unicode/utf8"
)

type DecisionID string
type TestID string

const (
	OutsideGraph = "outside_coverage_and_import_graph"
	ModelScore   = "model_score"
)

type Reason struct {
	Rule  string   `json:"rule"`
	Score *float64 `json:"score,omitempty"`
}

// Store admits a complete omitted set once per decision. Any error from
// Save or Lookup requires the caller to run the full suite.
type Store interface {
	Save(DecisionID, []TestID, map[TestID]Reason) error
	Lookup(DecisionID, TestID) (Reason, error)
}

var ErrFullSuite = errors.New("skip evidence unavailable: run full suite")

// Memory is a zero-value-ready Store. Each published batch is immutable.
type Memory struct {
	mu        sync.RWMutex
	decisions map[DecisionID]map[TestID]Reason
}

var _ Store = (*Memory)(nil)

func validID(s string) bool {
	if !utf8.ValidString(s) || utf8.RuneCountInString(s) > 1024 || strings.TrimSpace(s) == "" {
		return false
	}
	return strings.IndexFunc(s, func(r rune) bool { return r < 32 || r == 127 }) < 0
}

func (r Reason) valid() bool {
	switch r.Rule {
	case OutsideGraph:
		return r.Score == nil
	case ModelScore:
		return r.Score != nil && *r.Score >= 0 && *r.Score <= 1
	}
	return false
}

func (r Reason) clone() Reason {
	if r.Score != nil {
		score := *r.Score
		r.Score = &score
	}
	return r
}

func (r Reason) equal(other Reason) bool {
	if r.Rule != other.Rule {
		return false
	}
	return r.Score == nil || math.Float64bits(*r.Score) == math.Float64bits(*other.Score)
}

func (m *Memory) Save(decision DecisionID, omitted []TestID, reasons map[TestID]Reason) error {
	if !validID(string(decision)) || len(omitted) != len(reasons) {
		return fmt.Errorf("%w: invalid decision or incomplete batch", ErrFullSuite)
	}
	batch := make(map[TestID]Reason, len(omitted))
	for _, id := range omitted {
		r, ok := reasons[id]
		_, duplicate := batch[id]
		if !validID(string(id)) || duplicate || !ok || !r.valid() {
			return fmt.Errorf("%w: invalid omitted test or reason", ErrFullSuite)
		}
		batch[id] = r.clone()
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if prior, exists := m.decisions[decision]; exists {
		if maps.EqualFunc(prior, batch, Reason.equal) {
			return nil
		}
		return fmt.Errorf("%w: conflicting decision retry", ErrFullSuite)
	}
	if m.decisions == nil {
		m.decisions = make(map[DecisionID]map[TestID]Reason)
	}
	m.decisions[decision] = batch
	return nil
}

func (m *Memory) Lookup(decision DecisionID, id TestID) (Reason, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	r, ok := m.decisions[decision][id]
	if !ok {
		return Reason{}, fmt.Errorf("%w: missing stored reason", ErrFullSuite)
	}
	return r.clone(), nil
}

// Package retryreconcile accounts for observed P1 job durations. After #655
// sign-off, P1 assembly can supply one row per canonical job identity with
// its independently established elapsed minutes and attempt witness. These
// subtotals describe measured rows only. Untimed rows remain separate for
// the caller's coverage accounting.
package retryreconcile

import (
	"fmt"
	"math/big"
	"strings"
	"unicode/utf8"
)

// Witness describes the available evidence about a job's attempt.
type Witness uint8

const (
	Unknown Witness = iota
	First
	Retry
)

// Row carries exact elapsed minutes. Nil means the identity is untimed.
type Row struct {
	ID      string
	Attempt Witness
	Minutes *big.Rat
}

// Result holds independently owned totals. ExactRetry is nil when any
// measured row lacks attribution, even if that row measured zero minutes.
type Result struct {
	Measured   *big.Rat
	RetryLower *big.Rat
	ExactRetry *big.Rat
	Untimed    []Row
}

// Reconcile consumes a single observed sample. Each ID must already be
// canonical and may appear only once. Invalid evidence produces no result.
func Reconcile(rows []Row) (*Result, error) {
	result := &Result{Measured: new(big.Rat), RetryLower: new(big.Rat)}
	seen := make(map[string]struct{}, len(rows))
	exact := true
	for i, row := range rows {
		if row.ID == "" || !utf8.ValidString(row.ID) || strings.TrimSpace(row.ID) != row.ID {
			return nil, fmt.Errorf("row %d: invalid identity", i)
		}
		if _, exists := seen[row.ID]; exists {
			return nil, fmt.Errorf("row %d: repeated identity", i)
		}
		seen[row.ID] = struct{}{}
		if row.Attempt > Retry {
			return nil, fmt.Errorf("row %d: invalid attempt witness %d", i, row.Attempt)
		}
		if row.Minutes == nil {
			result.Untimed = append(result.Untimed, row)
			continue
		}
		if row.Minutes.Sign() < 0 {
			return nil, fmt.Errorf("row %d: negative minutes", i)
		}
		result.Measured.Add(result.Measured, row.Minutes)
		switch row.Attempt {
		case Retry:
			result.RetryLower.Add(result.RetryLower, row.Minutes)
		case Unknown:
			exact = false
		}
	}
	if exact {
		result.ExactRetry = new(big.Rat).Set(result.RetryLower)
	}
	return result, nil
}

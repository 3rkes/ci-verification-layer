package exactdurationrender

import (
	"errors"
	"math"
	"strings"
	"time"
)

const evidenceV1 = 1

type evidenceScope struct {
	repo     string
	from, to time.Time
}

type executionKey struct {
	repo, run, attempt, job string
}

type retryClass uint8

const (
	originalJob retryClass = iota + 1
	retriedJob
)

type membership struct {
	key   executionKey
	class retryClass
}

type observation struct {
	membership
	start   time.Time
	seconds *int64
}

type typedEvidence struct {
	version    int
	scope      evidenceScope
	resolution time.Duration
	rows       []observation
}

type evidenceTotals struct {
	rows, timed     int
	observed, retry *int64
}

func utcSecond(t time.Time) bool {
	return !t.IsZero() && t.Location() == time.UTC && t.Nanosecond() == 0
}

// assessEvidence has no production caller. V1 accepts normalized whole seconds
// only. The trusted roster covers all observed executions, even untimed ones,
// and says nothing about completeness of traversal outside that set.
func assessEvidence(in typedEvidence, want evidenceScope, roster []membership) (evidenceTotals, error) {
	if in.version != evidenceV1 || in.resolution != time.Second {
		return evidenceTotals{}, errors.New("unsupported evidence version or resolution")
	}
	if in.scope != want || strings.TrimSpace(want.repo) == "" ||
		!utcSecond(want.from) || !utcSecond(want.to) || !want.from.Before(want.to) {
		return evidenceTotals{}, errors.New("invalid or mismatched evidence scope")
	}

	remaining := make(map[executionKey]retryClass, len(roster))
	for _, m := range roster {
		remaining[m.key] = m.class
	}
	// A duplicate in the independent proof cannot certify even a zero.
	proven := len(roster) > 0 && len(remaining) == len(roster)
	seen := make(map[executionKey]bool, len(in.rows))
	out := evidenceTotals{rows: len(in.rows)}
	var observed, retry int64
	for _, row := range in.rows {
		k := row.key
		if k.repo != want.repo || k.run == "" || k.attempt == "" || k.job == "" || seen[k] {
			return evidenceTotals{}, errors.New("invalid or duplicate observation key")
		}
		seen[k] = true
		// Membership uses the start instant. Count the full duration across the end.
		if !utcSecond(row.start) || row.start.Before(want.from) || !row.start.Before(want.to) {
			return evidenceTotals{}, errors.New("invalid observation start")
		}
		if (row.class != originalJob && row.class != retriedJob) || remaining[k] != row.class {
			proven = false
		}
		delete(remaining, k)
		if row.seconds == nil {
			if row.class == retriedJob {
				proven = false
			}
			continue
		}
		s := *row.seconds
		if s < 0 || s > math.MaxInt64-observed {
			return evidenceTotals{}, errors.New("invalid duration or observed subtotal overflow")
		}
		observed += s
		out.timed++
		if row.class == retriedJob {
			// Nonnegative subset of the checked observed sum.
			retry += s
		}
	}
	if out.timed > 0 {
		out.observed = &observed
	}
	if proven && len(remaining) == 0 {
		out.retry = &retry
	}
	return out, nil
}

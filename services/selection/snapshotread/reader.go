// Package snapshotread reads one immutable, pre-normalized local fixture.
package snapshotread

import (
	"context"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/3rkes/ci-verification-layer/services/selection/coverageinput"
)

type Expected struct {
	Binding     coverageinput.Binding
	InventoryID string
	Tests       []string // Independently discovered, in canonical ascending order.
	Earliest    time.Time
}

type Fixture struct {
	Evidence   coverageinput.Evidence
	MeasuredAt time.Time
}

type Reason string

const (
	Missing  Reason = "missing"
	Invalid  Reason = "invalid"
	Stale    Reason = "stale"
	Late     Reason = "deadline"
	Canceled Reason = "canceled"
)

// Result's zero value requires a full suite. Only success contains coverage.
type Result struct {
	Evidence *coverageinput.Evidence
	Reason   Reason
}

func (r Result) FullSuite() bool { return r.Evidence == nil }

var head = regexp.MustCompile("^(?:[0-9a-f]{40}|[0-9a-f]{64})$")

func id(s string) bool {
	return len(s) <= 1024 && utf8.ValidString(s) && strings.TrimSpace(s) != "" && !strings.ContainsFunc(s, func(r rune) bool { return r < 32 || r == 127 })
}

func validate(w Expected, f Fixture, now time.Time) Result {
	e := f.Evidence
	if w.Binding != e.Binding || w.InventoryID != e.InventoryID || !id(w.InventoryID) || !id(e.Repo) || !head.MatchString(e.Head) || !id(e.Run) || !id(e.Attempt) || !slices.Contains([]string{"go", "jest", "vitest", "pytest"}, e.Runner) || !e.Usable || len(e.Reasons) != 0 {
		return Result{Reason: Invalid}
	}
	if w.Earliest.IsZero() || w.Earliest.After(now) || f.MeasuredAt.IsZero() || f.MeasuredAt.After(now) {
		return Result{Reason: Invalid}
	}
	if f.MeasuredAt.Before(w.Earliest) {
		return Result{Reason: Stale}
	}
	count := len(w.Tests)
	if count == 0 || count > 8192 || count != len(e.Tests) {
		return Result{Reason: Invalid}
	}
	e.Tests = slices.Clone(e.Tests)
	for i, t := range e.Tests {
		if !id(t.ID) || t.ID != w.Tests[i] || (i > 0 && e.Tests[i-1].ID >= t.ID) || t.Coverage == nil || len(t.Coverage) > 8192-count {
			return Result{Reason: Invalid}
		}
		count += len(t.Coverage)
		for j, p := range t.Coverage {
			if !id(p) || p == "." || !fs.ValidPath(p) || strings.ContainsAny(p, "\\:") || (j > 0 && t.Coverage[j-1] >= p) {
				return Result{Reason: Invalid}
			}
		}
		e.Tests[i].Coverage = slices.Clone(t.Coverage)
	}
	return Result{Evidence: &e}
}

// Read consumes a single value from a trusted in-process fixture producer.
// The context carries the original request deadline; it is never restarted.
func Read(ctx context.Context, want Expected, source <-chan Fixture) Result {
	return read(ctx, want, source, time.Now)
}

func read(ctx context.Context, want Expected, source <-chan Fixture, now func() time.Time) Result {
	if ctx == nil {
		return Result{Reason: Invalid}
	}
	deadline, ok := ctx.Deadline()
	if !ok || deadline.Sub(now()) > 3*time.Second {
		return Result{Reason: Invalid}
	}
	status := func() Reason {
		if ctx.Err() == context.Canceled {
			return Canceled
		}
		if ctx.Err() != nil || !now().Before(deadline) {
			return Late
		}
		return ""
	}
	if why := status(); why != "" {
		return Result{Reason: why}
	}
	if source == nil {
		return Result{Reason: Missing}
	}
	var result Result
	select {
	case <-ctx.Done():
	case f, ok := <-source:
		if ok {
			result = validate(want, f, now())
		} else {
			result.Reason = Missing
		}
	}
	if why := status(); why != "" {
		return Result{Reason: why}
	}
	return result
}

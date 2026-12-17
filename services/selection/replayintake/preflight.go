// Package replayintake checks one synthetic held-out attempt in memory.
// For any future recorded use, Dot 4 must first qualify the attempt under #44
// and supply the held-out scope and complete reference rosters independently
// of the observed rows. This check cannot establish provenance or qualification.
package replayintake

import "strings"

// Scope uses opaque fixture keys. Attempt distinguishes retries on the same tree.
type Scope struct {
	Repository, TestedTree, Runner, Attempt string
}

type Roster struct {
	Complete bool
	Members  []string
}

type Fixture struct {
	Scope               Scope
	HeldOut             bool
	Tests, ChangedPaths Roster
}

// Result contains only bounded aggregate outcomes. Only Eligible may count
// toward a fixture comparison denominator. The zero value is incomplete.
type Result uint8

const (
	IncompleteScope Result = iota
	OutsideHoldout
	ScopeMismatch
	IncompleteTests
	IncompletePaths
	Eligible
)

// Preflight compares exact, unordered sets without normalizing identifiers.
// The reference is the independently specified fixture, never inferred from observed.
func Preflight(reference, observed Fixture) Result {
	s := reference.Scope
	switch {
	case !reference.HeldOut || !observed.HeldOut:
		return OutsideHoldout
	case !valid(s.Repository) || !valid(s.TestedTree) || !valid(s.Runner) || !valid(s.Attempt):
		return IncompleteScope
	case s != observed.Scope:
		return ScopeMismatch
	case !exact(reference.Tests, observed.Tests):
		return IncompleteTests
	case !exact(reference.ChangedPaths, observed.ChangedPaths):
		return IncompletePaths
	default:
		return Eligible
	}
}

func valid(key string) bool {
	return key != "" && strings.TrimSpace(key) == key && !strings.ContainsAny(key, "\x00\r\n")
}

func exact(want, got Roster) bool {
	if !want.Complete || !got.Complete || len(want.Members) == 0 || len(want.Members) != len(got.Members) {
		return false
	}
	remaining := make(map[string]bool, len(want.Members))
	for _, key := range want.Members {
		if !valid(key) || remaining[key] {
			return false
		}
		remaining[key] = true
	}
	for _, key := range got.Members {
		if !remaining[key] {
			return false
		}
		delete(remaining, key)
	}
	return len(remaining) == 0
}

// Package replayintake checks one synthetic held-out attempt in memory.
// For any future recorded use, Dot 4 must first qualify the attempt under #44
// and supply the held-out scope and complete reference rosters independently
// of the observed rows. This check cannot establish provenance or qualification.
package replayintake

import (
	"strings"
	"testing"
)

// scope uses opaque fixture keys. The attempt distinguishes retries on the same tree.
type scope struct {
	repository, testedTree, runner, attempt string
}

type roster struct {
	complete bool
	members  []string
}

type fixture struct {
	scope               scope
	heldOut             bool
	tests, changedPaths roster
}

// result contains only bounded aggregate outcomes. Only eligible may count
// toward a fixture comparison denominator. The zero value is incomplete.
type result uint8

const (
	incompleteScope result = iota
	outsideHoldout
	scopeMismatch
	incompleteTests
	incompletePaths
	eligible
)

// preflight compares exact, unordered sets without normalizing identifiers.
// The reference is the independently specified fixture, never inferred from observed.
func preflight(reference, observed fixture) result {
	s := reference.scope
	switch {
	case !reference.heldOut || !observed.heldOut:
		return outsideHoldout
	case !valid(s.repository) || !valid(s.testedTree) || !valid(s.runner) || !valid(s.attempt):
		return incompleteScope
	case s != observed.scope:
		return scopeMismatch
	case !exact(reference.tests, observed.tests):
		return incompleteTests
	case !exact(reference.changedPaths, observed.changedPaths):
		return incompletePaths
	default:
		return eligible
	}
}

func valid(key string) bool {
	return key != "" && strings.TrimSpace(key) == key && !strings.ContainsAny(key, "\x00\r\n")
}

func exact(want, got roster) bool {
	if !want.complete || !got.complete || len(want.members) == 0 || len(want.members) != len(got.members) {
		return false
	}
	remaining := make(map[string]bool, len(want.members))
	for _, key := range want.members {
		if !valid(key) || remaining[key] {
			return false
		}
		remaining[key] = true
	}
	for _, key := range got.members {
		if !remaining[key] {
			return false
		}
		delete(remaining, key)
	}
	return len(remaining) == 0
}

func newFixture() fixture {
	return fixture{
		scope:        scope{"fixture/repo", "tree", "go test", "attempt-1"},
		heldOut:      true,
		tests:        roster{true, []string{"TestOne", "TestTwo"}},
		changedPaths: roster{true, []string{"a.go", "b.go"}},
	}
}

func TestExactHeldOutAttemptEligible(t *testing.T) {
	got := newFixture()
	got.tests.members = []string{"TestTwo", "TestOne"}
	got.changedPaths.members = []string{"b.go", "a.go"}
	if result := preflight(newFixture(), got); result != eligible {
		t.Fatalf("reordered complete fixture returned %d", result)
	}
}

func TestSameCountWrongMemberExcluded(t *testing.T) {
	got := newFixture()
	got.tests.members[0] = "TestOther"
	if result := preflight(newFixture(), got); result != incompleteTests {
		t.Fatalf("substituted test returned %d", result)
	}
	got = newFixture()
	got.changedPaths.members[1] = "B.go"
	if result := preflight(newFixture(), got); result != incompletePaths {
		t.Fatalf("substituted path returned %d", result)
	}
}

func TestOutOfScopeAttemptsExcluded(t *testing.T) {
	for name, change := range map[string]func(*fixture){
		"repository": func(f *fixture) { f.scope.repository += "-fork" },
		"tree":       func(f *fixture) { f.scope.testedTree += "-other" },
		"runner":     func(f *fixture) { f.scope.runner = "pytest" },
		"retry":      func(f *fixture) { f.scope.attempt = "attempt-2" },
		"training":   func(f *fixture) { f.heldOut = false },
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture()
			change(&f)
			if preflight(newFixture(), f) == eligible || preflight(f, newFixture()) == eligible {
				t.Fatal("out-of-scope fixture entered denominator")
			}
		})
	}
	f := newFixture()
	f.scope.testedTree = ""
	if preflight(f, f) != incompleteScope {
		t.Fatal("matching missing tree accepted")
	}
}

func TestIndependentCompleteRostersRequired(t *testing.T) {
	for _, bad := range []roster{
		{false, []string{"a", "b"}},
		{true, nil},
		{true, []string{"a", "a"}},
		{true, []string{"a", " "}},
		{true, []string{"a"}},
		{true, []string{"a", "b", "c"}},
	} {
		good := roster{true, []string{"a", "b"}}
		for _, pair := range [][2]roster{{bad, good}, {good, bad}} {
			ref, got := newFixture(), newFixture()
			ref.tests, got.tests = pair[0], pair[1]
			if preflight(ref, got) != incompleteTests {
				t.Fatal("invalid test roster accepted")
			}
			ref, got = newFixture(), newFixture()
			ref.changedPaths, got.changedPaths = pair[0], pair[1]
			if preflight(ref, got) != incompletePaths {
				t.Fatal("invalid path roster accepted")
			}
		}
	}
}

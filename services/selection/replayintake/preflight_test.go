package replayintake

import "testing"

func fixture() Fixture {
	return Fixture{
		Scope:        Scope{"fixture/repo", "tree", "go test", "attempt-1"},
		HeldOut:      true,
		Tests:        Roster{true, []string{"TestOne", "TestTwo"}},
		ChangedPaths: Roster{true, []string{"a.go", "b.go"}},
	}
}

func TestExactHeldOutAttemptEligible(t *testing.T) {
	got := fixture()
	got.Tests.Members = []string{"TestTwo", "TestOne"}
	got.ChangedPaths.Members = []string{"b.go", "a.go"}
	if result := Preflight(fixture(), got); result != Eligible {
		t.Fatalf("reordered complete fixture returned %d", result)
	}
}

func TestSameCountWrongMemberExcluded(t *testing.T) {
	got := fixture()
	got.Tests.Members[0] = "TestOther"
	if result := Preflight(fixture(), got); result != IncompleteTests {
		t.Fatalf("substituted test returned %d", result)
	}
	got = fixture()
	got.ChangedPaths.Members[1] = "B.go"
	if result := Preflight(fixture(), got); result != IncompletePaths {
		t.Fatalf("substituted path returned %d", result)
	}
}

func TestOutOfScopeAttemptsExcluded(t *testing.T) {
	for name, change := range map[string]func(*Fixture){
		"repository": func(f *Fixture) { f.Scope.Repository += "-fork" },
		"tree":       func(f *Fixture) { f.Scope.TestedTree += "-other" },
		"runner":     func(f *Fixture) { f.Scope.Runner = "pytest" },
		"retry":      func(f *Fixture) { f.Scope.Attempt = "attempt-2" },
		"training":   func(f *Fixture) { f.HeldOut = false },
	} {
		t.Run(name, func(t *testing.T) {
			f := fixture()
			change(&f)
			if Preflight(fixture(), f) == Eligible || Preflight(f, fixture()) == Eligible {
				t.Fatal("out-of-scope fixture entered denominator")
			}
		})
	}
	f := fixture()
	f.Scope.TestedTree = ""
	if Preflight(f, f) != IncompleteScope {
		t.Fatal("matching missing tree accepted")
	}
}

func TestIndependentCompleteRostersRequired(t *testing.T) {
	for _, bad := range []Roster{
		{false, []string{"a", "b"}},
		{true, nil},
		{true, []string{"a", "a"}},
		{true, []string{"a", " "}},
		{true, []string{"a"}},
		{true, []string{"a", "b", "c"}},
	} {
		good := Roster{true, []string{"a", "b"}}
		for _, pair := range [][2]Roster{{bad, good}, {good, bad}} {
			ref, got := fixture(), fixture()
			ref.Tests, got.Tests = pair[0], pair[1]
			if Preflight(ref, got) != IncompleteTests {
				t.Fatal("invalid test roster accepted")
			}
			ref, got = fixture(), fixture()
			ref.ChangedPaths, got.ChangedPaths = pair[0], pair[1]
			if Preflight(ref, got) != IncompletePaths {
				t.Fatal("invalid path roster accepted")
			}
		}
	}
}

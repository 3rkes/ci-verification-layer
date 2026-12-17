package measurementplan

import (
	"regexp"
	"strconv"
	"testing"
)

func TestExactProbePlan(t *testing.T) {
	inputs := []Identity{
		{"alpha", "TestRead"}, {"beta", "TestRead"}, {"alpha", "TestA.+(x)|B"},
		{"alpha", "TestWrite"}, {"alpha", "TestWrite"}, {"alpha", ""},
		{"alpha", "TestRead/child"}, {"", "TestOther"},
	}
	plan := ExactProbePlan(inputs, 17)
	if len(plan.Probes) != 3 || len(plan.Summaries) != len(inputs) {
		t.Fatalf("unexpected plan: %+v", plan)
	}
	t.Run("exact", func(t *testing.T) {
		re := regexp.MustCompile(plan.Probes[0].RunPattern)
		if !re.MatchString("TestRead") || re.MatchString("TestReader") || re.MatchString("XTestRead") {
			t.Fatal(re)
		}
	})
	t.Run("literal", func(t *testing.T) {
		re := regexp.MustCompile(plan.Probes[2].RunPattern)
		if !re.MatchString(inputs[2].Name) || re.MatchString("TestAxx") || re.MatchString("B") {
			t.Fatal(re)
		}
	})
	t.Run("packages", func(t *testing.T) {
		for i, p := range plan.Probes {
			if p.Package != inputs[i].Package || p.Alias != plan.Summaries[i].Alias || !regexp.MustCompile(p.RunPattern).MatchString(inputs[i].Name) {
				t.Fatalf("probe %d: %+v", i, p)
			}
		}
	})
	t.Run("unknown", func(t *testing.T) {
		for i, reason := range []string{"", "", "", "duplicate", "duplicate", "missing name", "subtest", "missing package"} {
			want := Summary{Alias: "case-" + strconv.Itoa(i+1), Coverage: "unknown", Omission: reason}
			if got := plan.Summaries[i]; got != want {
				t.Errorf("got %+v, want %+v", got, want)
			}
		}
	})
	t.Run("exit", func(t *testing.T) {
		if plan.OriginalExit != 17 || ExactProbePlan(inputs, 0).OriginalExit != 0 {
			t.Fatal("original status changed")
		}
	})
}

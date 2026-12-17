// Package measurementplan models synthetic probes without running tests.
package measurementplan

import (
	"regexp"
	"strconv"
	"strings"
)

type Identity struct{ Package, Name string }

type Probe struct{ Alias, Package, RunPattern string }

type Summary struct {
	Alias    string
	Coverage string
	Omission string
}

type Plan struct {
	OriginalExit int
	Probes       []Probe
	Summaries    []Summary
}

// ExactProbePlan only describes possible measurements. Even a complete set
// of patterns supplies no coverage results or evidence of zero misses.
func ExactProbePlan(inputs []Identity, originalExit int) Plan {
	counts := make(map[Identity]int)
	for _, id := range inputs {
		counts[id]++
	}

	plan := Plan{OriginalExit: originalExit}
	for i, id := range inputs {
		s := Summary{Alias: "case-" + strconv.Itoa(i+1), Coverage: "unknown"}
		switch {
		case strings.TrimSpace(id.Package) == "":
			s.Omission = "missing package"
		case strings.TrimSpace(id.Name) == "":
			s.Omission = "missing name"
		case strings.Contains(id.Name, "/"):
			s.Omission = "subtest"
		case counts[id] > 1:
			s.Omission = "duplicate"
		default:
			plan.Probes = append(plan.Probes, Probe{
				Alias: s.Alias, Package: id.Package, RunPattern: "^" + regexp.QuoteMeta(id.Name) + "$",
			})
		}
		plan.Summaries = append(plan.Summaries, s)
	}
	return plan
}

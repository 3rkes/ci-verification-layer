package contract

import (
	"encoding/json"
	"maps"
	"testing"
)

type fullRunEvidence struct {
	results   comparison
	deficient map[key]bool
}

func (e fullRunEvidence) complete() bool {
	return e.results.total != nil && len(e.deficient) == 0
}

func verifyFullRun(t *testing.T, v authority, j scope, events []event) fullRunEvidence {
	t.Helper()
	// Independent wire expectations: an absent field cannot satisfy [].
	want := map[key]string{
		{a, 1}: `["src/shared","src/selected"]`,
		{b, 1}: `[]`,
		{b, 2}: `["src/shared"]`,
	}
	data, err := json.Marshal(events)
	if err != nil {
		t.Fatal(err)
	}
	var wire []struct {
		key
		Coverage json.RawMessage `json:"coverage"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		t.Fatal(err)
	}
	deficient := make(map[key]bool)
	seen := make(map[key]bool)
	for _, r := range wire {
		seen[r.key] = true
		if paths, ok := want[r.key]; !ok || string(r.Coverage) != paths {
			deficient[r.key] = true
		}
	}
	for k := range want {
		if !seen[k] {
			deficient[k] = true
		}
	}
	return fullRunEvidence{reconcile(v, j, collected(), events), deficient}
}

func TestFullRunCoverageCompleteness(t *testing.T) {
	for _, runner := range []string{"pytest", "jest", "vitest", "go"} {
		t.Run(runner, func(t *testing.T) {
			v, j, r := trust(t), job(), rows()
			v.Scope.Runner, j.Runner = runner, runner
			for i := range r {
				r[i].Runner = runner
			}
			native := coverageTrace{[]event{r[2], r[0], r[1], r[2]}, 1}
			a1 := measurement(a, 1, []string{"src/shared", "src/selected"})
			b1 := measurement(b, 1, []string{})
			b2 := measurement(b, 2, []string{"src/shared"})
			a1.runner, b1.runner, b2.runner = runner, runner, runner
			// B2's paths are a subset of A1's, so substitution preserves the suite union.
			wrong := b2
			wrong.paths = a1.paths
			for _, tc := range []struct {
				name               string
				deliveries         []coverageDelivery
				terminal, complete bool
				deficient          map[key]bool
			}{
				{"reordered and redelivered", []coverageDelivery{b1, b2, a1, b2}, true, true, nil},
				{"missing A1", []coverageDelivery{b1, b2}, true, false, map[key]bool{{a, 1}: true}},
				{"omitted empty B1", []coverageDelivery{a1, b2}, true, false, map[key]bool{{b, 1}: true}},
				{"missing B2", []coverageDelivery{a1, b1}, true, false, map[key]bool{{b, 2}: true}},
				{"A1 paths on B2", []coverageDelivery{a1, b1, wrong}, true, false, map[key]bool{{b, 2}: true}},
				{"nonterminal", []coverageDelivery{a1, b1, b2}, false, false, nil},
			} {
				t.Run(tc.name, func(t *testing.T) {
					evidence := v
					evidence.Terminal = tc.terminal
					joined := joinCoverage(native, tc.deliveries)
					if joined.exit != 1 {
						t.Fatalf("exit %d, want 1", joined.exit)
					}
					got := verifyFullRun(t, evidence, j, joined.events)
					check(t, got.results, tc.terminal, key{b, 2})
					if got.complete() != tc.complete || !maps.Equal(got.deficient, tc.deficient) {
						t.Fatalf("complete=%t deficient=%v, want complete=%t deficient=%v", got.complete(), got.deficient, tc.complete, tc.deficient)
					}
				})
			}
		})
	}
}

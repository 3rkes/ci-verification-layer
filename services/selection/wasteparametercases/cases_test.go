// From services/selection: go test -count=1 -v ./wasteparametercases -run '^TestParameterCases$'
// Synthetic ledger acceptance only. The reporter supplies stable IDs independently
// of display names. No framework discovery or runtime behavior is asserted.
package wasteparametercases_test

import (
	"reflect"
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/wasteflake"
)

func TestParameterCases(t *testing.T) {
	type row struct {
		display, id string
		ms          int64
		paths       []string
	}
	type measurement struct {
		ms    int64
		paths []string
	}
	a := row{"parse", "parse[alpha]", 11, []string{"src/a.go"}}
	b := row{"parse", "parse[beta]", 29, []string{"src/b.go"}}
	parent := row{"parse", "parse", 47, []string{"src/a.go", "src/b.go"}}

	// The parent has its own measured duration, including overhead. Neither
	// the combined paths nor any fraction of that duration belongs to a child.
	cases := map[string]measurement{
		"parse[alpha]": {11, []string{"src/a.go"}},
		"parse[beta]":  {29, []string{"src/b.go"}},
	}
	for _, tc := range []struct {
		name  string
		input []row
		want  map[string]measurement
	}{
		{"forward", []row{a, b}, cases},
		{"reverse", []row{b, a}, cases},
		{"parent_only", []row{parent}, map[string]measurement{
			"parse": {47, []string{"src/a.go", "src/b.go"}},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var events []wasteflake.Observation
			for _, r := range tc.input {
				if r.display != "parse" {
					t.Fatal("fixture requires a shared display name")
				}
				key := wasteflake.Key{
					Repo: "synthetic/parser", HeadSHA: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
					Runner: "pytest", RunID: "run1", RunAttemptID: "attempt1", TestID: r.id, TestAttempt: 1,
				}
				events = append(events, wasteflake.Observation{
					Key: key, DurationMS: &r.ms, Coverage: r.paths, Result: "passed", ObservedAt: "2026-01-01T00:00:00Z",
				})
			}
			// No flake classifications are needed to inspect measured entries.
			report := wasteflake.Attribute(events, nil)
			if len(report.Entries) != len(tc.want) || len(report.MissingIdentity) != 0 {
				t.Fatalf("unexpected ledger keys or unbound observations: %+v", report)
			}
			got := make(map[string]measurement)
			for key, entry := range report.Entries {
				if len(entry.Observations) != 1 || entry.Redeliveries != 0 {
					t.Fatalf("%s: expected one observation, got %+v", key.TestID, entry)
				}
				obs := entry.Observations[0]
				if obs.Key != key || obs.DurationMS == nil {
					t.Fatalf("%s: invalid observation %+v", key.TestID, obs)
				}
				got[key.TestID] = measurement{*obs.DurationMS, obs.Coverage}
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

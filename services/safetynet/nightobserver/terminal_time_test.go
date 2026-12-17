package nightobserver

import (
	"encoding/json"
	"testing"
	"time"
)

func TestPollTerminalWindowInstants(t *testing.T) {
	_, source, candidate := fixture(t)
	utc := source.fixed(candidate.a, Occurrence{omittedAlias, 1}, Occurrence{selectedAlias, 1})
	named := utc
	zone := time.FixedZone("nightly", 0)
	named.Target.Start = named.Target.Start.In(zone)
	named.Target.End = named.Target.End.In(zone)

	start, end, workflow, decision, attempt, conflict := named, named, named, named, named, named
	start.Target.Start = start.Target.Start.Add(time.Nanosecond)
	end.Target.End = end.Target.End.Add(time.Nanosecond)
	workflow.Target.WorkflowID = "other.yml"
	decision.Decision.DecisionID = "other"
	attempt.Attempt.RunAttemptID = "other"
	conflict.Occurrences = []Occurrence{{omittedAlias, 2}, {selectedAlias, 1}}

	for _, tc := range []struct {
		name    string
		records []Terminal
		final   bool
	}{
		{"UTC", []Terminal{utc}, true},
		{"named zero offset", []Terminal{named}, true},
		{"start off by 1ns", []Terminal{start}, false},
		{"end off by 1ns", []Terminal{end}, false},
		{"foreign workflow", []Terminal{workflow}, false},
		{"foreign decision", []Terminal{decision}, false},
		{"foreign attempt", []Terminal{attempt}, false},
		{"conflict first", []Terminal{conflict, utc}, false},
		{"conflict last", []Terminal{utc, conflict}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o, f, a := fixture(t)
			a.results.Events = []json.RawMessage{
				row(a.a, omittedAlias, 1, "failed"),
				row(a.a, selectedAlias, 1, "passed"),
			}
			f.runs = []run{a}
			f.terminals = tc.records
			r := check(t, o, f, 1, 1, tc.final)
			if r.ObservedMisses[0] != (Miss{a.a, omittedAlias, 1}) {
				t.Fatalf("unexpected omitted failure: %+v", r.ObservedMisses)
			}
		})
	}
}

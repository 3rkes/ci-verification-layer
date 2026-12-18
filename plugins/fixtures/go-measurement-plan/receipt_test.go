package measurementplan

import "testing"

func TestProbeExecutionWitness(t *testing.T) {
	probe := ExactProbePlan([]Identity{{"alpha", "TestRead"}}, 17).Probes[0]
	start := Event{"alpha", "", "start"}
	run := Event{"alpha", "TestRead", "run"}
	pass := Event{"alpha", "TestRead", "pass"}
	fail := Event{"alpha", "TestRead", "fail"}
	end := Event{"alpha", "", "pass"}
	failed := Event{"alpha", "", "fail"}
	sibling := Event{"alpha", "TestReader", "run"}

	for _, tc := range []struct {
		name   string
		events []Event
		want   string
	}{
		{"match", []Event{start, run, {"alpha", "TestRead", "output"}, pass, end}, "pass"},
		{"failure", []Event{start, run, fail, failed}, "fail"},
		{"package only", []Event{start, end}, "unknown"},
		{"wrong package", []Event{start, {"beta", "TestRead", "run"}, pass, end}, "unknown"},
		{"sibling only", []Event{start, sibling, {"alpha", "TestReader", "pass"}, end}, "unknown"},
		{"extra sibling", []Event{start, run, pass, sibling, {"alpha", "TestReader", "pass"}, end}, "unknown"},
		{"duplicate execution", []Event{start, run, pass, run, pass, end}, "unknown"},
		{"duplicate run", []Event{start, run, run, pass, end}, "unknown"},
		{"duplicate terminal", []Event{start, run, pass, pass, end}, "unknown"},
		{"duplicate start", []Event{start, start, run, pass, end}, "unknown"},
		{"duplicate package terminal", []Event{start, run, pass, end, end}, "unknown"},
		{"skip", []Event{start, run, {"alpha", "TestRead", "skip"}, end}, "unknown"},
		{"missing start", []Event{run, pass, end}, "unknown"},
		{"missing run", []Event{start, pass, end}, "unknown"},
		{"missing test terminal", []Event{start, run, end}, "unknown"},
		{"missing package terminal", []Event{start, run, pass}, "unknown"},
		{"conflicting terminal", []Event{start, run, pass, failed}, "unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, exit := range []int{0, 17} {
				got := ProbeExecutionWitness(probe, tc.events, exit)
				want := Receipt{"case-1", tc.want, "unknown", "unknown", exit}
				if got != want {
					t.Errorf("got %+v, want %+v", got, want)
				}
			}
		})
	}
}

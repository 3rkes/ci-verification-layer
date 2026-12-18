package measurementplan

// Event models a go test -json lifecycle event. An empty Test denotes the package.
type Event struct {
	Package, Test, Action string
}

type Receipt struct {
	Alias, Outcome, Coverage, SelectionMisses string
	OriginalExit                              int
}

// ProbeExecutionWitness checks one synthetic stream in order. Execution
// alone supplies neither coverage nor a comparison with the full suite.
func ProbeExecutionWitness(probe Probe, events []Event, originalExit int) Receipt {
	r := Receipt{probe.Alias, "unknown", "unknown", "unknown", originalExit}
	var started, running, finished bool
	var outcome string
	for _, e := range events {
		if finished || e.Package != probe.Package {
			return r
		}
		if e.Action == "output" {
			continue
		}
		if e.Test == "" {
			switch e.Action {
			case "start":
				if started {
					return r
				}
				started = true
			case "pass", "fail":
				if outcome != e.Action {
					return r
				}
				finished = true
			default:
				return r
			}
			continue
		}

		// Reuse the planner's literal identity rules, including subtest exclusion.
		plan := ExactProbePlan([]Identity{{e.Package, e.Test}}, originalExit)
		if !started || len(plan.Probes) != 1 || plan.Probes[0].RunPattern != probe.RunPattern {
			return r
		}
		switch e.Action {
		case "run":
			if running || outcome != "" {
				return r
			}
			running = true
		case "pass", "fail":
			if !running {
				return r
			}
			running = false
			outcome = e.Action
		default:
			return r
		}
	}
	if finished {
		r.Outcome = outcome
	}
	return r
}

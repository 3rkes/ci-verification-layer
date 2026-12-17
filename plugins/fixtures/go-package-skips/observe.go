package packageskips

type event struct {
	Action, Package, Test, Output string
}

type key struct{ pkg, test string }

type totals struct{ passed, failed, skipped, unobserved int }

type report struct {
	packages, cases   totals
	failures          []key
	unmatchedFailures int
	exit              int
	complete          bool
}

// Each inventory entry needs its own terminal in this single execution.
// A package terminal never supplies an outcome for a named case.
func observe(events []event, exit int) report {
	inventory := [...]key{{"p0", ""}, {"p1", ""}, {"p1", "t0"}, {"p1", "t1"}}
	outcomes := make(map[key]string)
	result := report{exit: exit, complete: true}
	for _, e := range events {
		switch e.Action {
		case "pass", "skip", "fail":
		default:
			continue
		}
		k := key{e.Package, e.Test}
		if outcomes[k] != "" {
			result.complete = false
			if outcomes[k] == "fail" {
				continue
			}
		}
		outcomes[k] = e.Action
	}
	for _, k := range inventory {
		counts := &result.cases
		if k.test == "" {
			counts = &result.packages
		}
		switch outcomes[k] {
		case "pass":
			counts.passed++
		case "skip":
			counts.skipped++
		case "fail":
			counts.failed++
			result.failures = append(result.failures, k)
		default:
			counts.unobserved++
			result.complete = false
		}
		delete(outcomes, k)
	}
	// Unknown terminals invalidate coverage without exposing arbitrary names.
	if len(outcomes) > 0 {
		for _, action := range outcomes {
			if action == "fail" {
				result.unmatchedFailures++
			}
		}
		result.complete = false
	}
	return result
}

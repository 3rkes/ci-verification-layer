// Package outcome accounts for repository-owned synthetic selector attempts.
package outcome

import "time"

type Result string

const (
	Selected      Result = "selected"
	FullSuite     Result = "full_suite"
	InvalidResult Result = "invalid"
	UnknownResult Result = "unknown"
	TimedOut      Result = "timeout"
)

// Attempt describes a fake producer's observation. Elapsed is the time since
// receipt at the decision, failure, or latest observation of an unfinished call.
type Attempt struct {
	Result  Result
	Elapsed time.Duration
}

type Counts struct {
	Received, Terminal, Invalid, Unknown, Timeout int
	FullSuite                                     int             // Full-suite decisions included in Terminal.
	DecisionLatency                               []time.Duration // One observation per valid, timely decision.
}

// Count classifies each input once and preserves the order of latency observations.
func Count(attempts []Attempt) Counts {
	c := Counts{Received: len(attempts)}
	for _, a := range attempts {
		switch {
		case a.Elapsed < 0:
			c.Invalid++
		case a.Elapsed >= 3*time.Second || a.Result == TimedOut:
			c.Timeout++
		case a.Result == Selected || a.Result == FullSuite:
			c.Terminal++
			if a.Result == FullSuite {
				c.FullSuite++
			}
			c.DecisionLatency = append(c.DecisionLatency, a.Elapsed)
		case a.Result == InvalidResult:
			c.Invalid++
		default:
			c.Unknown++
		}
	}
	return c
}

// Package confidence gates an in-memory proposal for a single repository decision.
package confidence

import (
	"strings"
	"unicode/utf8"

	"github.com/3rkes/ci-verification-layer/services/selection/reasonevidence"
)

// Safety is the completed safety evaluation. A nil Required map means unknown.
type Safety struct {
	FullSuite bool
	Required  map[string]bool
}

// Proposal contains one model or graph decision per inventory test. Run votes
// have no skip reason. A model skip carries the original per-test failure score.
type Proposal struct {
	Run    bool
	Reason reasonevidence.Reason
}

type Decision struct {
	FullSuite      bool
	FallbackReason string
	Selected       []string
	Skipped        map[string]reasonevidence.Reason
}

func full(reason string) Decision { return Decision{FullSuite: true, FallbackReason: reason} }

func unit(v *float64) bool { return v != nil && *v >= 0 && *v <= 1 }

// Evaluate requires a coverage vote, safety vote and proposal for every test.
// The repository cutoff applies only to overall confidence. Output follows
// inventory order and owns its skip scores. Callers supply no evidence on error.
func Evaluate(inventory []string, covered map[string]bool, safety Safety, proposals map[string]Proposal, confidence, cutoff *float64) Decision {
	if safety.FullSuite {
		return full("unsafe_change")
	}
	n := len(inventory)
	if !unit(confidence) || !unit(cutoff) || n == 0 || len(covered) != n || len(safety.Required) != n || len(proposals) != n {
		return full("missing_evidence")
	}
	if *confidence < *cutoff {
		return full("low_confidence")
	}
	result := Decision{Skipped: make(map[string]reasonevidence.Reason)}
	seen := make(map[string]bool, n)
	for _, id := range inventory {
		covers, c := covered[id]
		required, s := safety.Required[id]
		p, m := proposals[id]
		if seen[id] || !utf8.ValidString(id) || strings.TrimSpace(id) == "" || utf8.RuneCountInString(id) > 1024 || strings.ContainsFunc(id, func(r rune) bool { return r < 32 || r == 127 || r == utf8.RuneError }) || !c || !s || !m {
			return full("missing_evidence")
		}
		seen[id] = true
		r := p.Reason
		switch {
		case p.Run && r == (reasonevidence.Reason{}):
		case !p.Run && r.Rule == reasonevidence.OutsideGraph && r.Score == nil:
		case !p.Run && r.Rule == reasonevidence.ModelScore && unit(r.Score):
			score := *r.Score
			r.Score = &score
		default:
			return full("missing_evidence")
		}
		if covers || required || p.Run {
			result.Selected = append(result.Selected, id)
		} else {
			result.Skipped[id] = r
		}
	}
	if len(result.Selected) == 0 {
		return full("missing_evidence")
	}
	return result
}

// Package diagnosticfixture renders synthetic CLI diagnostics for offline checks.
package diagnosticfixture

type Status uint8
type Reason uint8

// Zero is reserved for missing or unknown evidence in both enums.
const (
	StatusSelected  Status = 1
	StatusFullSuite Status = 2
)

const (
	ReasonValidated      Reason = 1
	ReasonIncompleteDiff Reason = 2
	ReasonLowConfidence  Reason = 3
)

// Project returns one newline-terminated diagnostic. Only recognized pairs
// can describe a decision. These fixture labels never authorize a test skip.
func Project(status Status, reason Reason) string {
	switch status {
	case StatusSelected:
		if reason == ReasonValidated {
			return "{\"status\":\"selected\",\"reason\":\"validated\"}\n"
		}
	case StatusFullSuite:
		switch reason {
		case ReasonIncompleteDiff:
			return "{\"status\":\"full_suite\",\"reason\":\"incomplete_diff\"}\n"
		case ReasonLowConfidence:
			return "{\"status\":\"full_suite\",\"reason\":\"low_confidence\"}\n"
		}
	}
	return "{\"status\":\"unknown\",\"reason\":\"unknown\"}\n"
}

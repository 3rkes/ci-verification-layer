package wasteinfrastructurefailure

import "testing"

type occurrence struct {
	test, revision, outcome string
	seconds                 int
	runnerInterrupted       bool
}

type attribution struct {
	flakySeconds, infrastructureRetrySeconds int
	unknownAttempts                          int
}

// Each input slice is the ordered retry history of one synthetic test run.
func attribute(attempts []occurrence) attribution {
	var result attribution
	var priorFailure *occurrence
	for i, attempt := range attempts {
		if attempt.runnerInterrupted {
			result.infrastructureRetrySeconds += attempt.seconds
		}
		switch {
		case attempt.runnerInterrupted || attempt.test == "" || attempt.revision == "":
			result.unknownAttempts++
			priorFailure = nil
		case attempt.outcome == "fail":
			priorFailure = &attempts[i]
		case attempt.outcome == "pass":
			if priorFailure != nil && priorFailure.test == attempt.test && priorFailure.revision == attempt.revision {
				result.flakySeconds += priorFailure.seconds
			}
			priorFailure = nil
		default:
			result.unknownAttempts++
			priorFailure = nil
		}
	}
	return result
}

func TestFlakyPairAndRunnerRetry(t *testing.T) {
	const revision = "1234567890abcdef1234567890abcdef12345678"
	pair := []occurrence{
		{test: "alpha", revision: revision, outcome: "fail", seconds: 17},
		{test: "alpha", revision: revision, outcome: "pass", seconds: 11},
		{test: "alpha", revision: revision, outcome: "pass", seconds: 13},
	}
	if got, want := attribute(pair), (attribution{flakySeconds: 17}); got != want {
		t.Fatalf("fail/pass and repeated pass: got %+v, want %+v", got, want)
	}
	for _, outcome := range []string{"canceled", ""} {
		retry := []occurrence{
			{test: "beta", revision: revision, outcome: outcome, seconds: 23, runnerInterrupted: true},
			{test: "beta", revision: revision, outcome: "pass", seconds: 7},
		}
		if got, want := attribute(retry), (attribution{infrastructureRetrySeconds: 23, unknownAttempts: 1}); got != want {
			t.Errorf("interruption outcome %q and recovery: got %+v, want %+v", outcome, got, want)
		}
	}
}

func TestRecoveryRequiresMatchingFailure(t *testing.T) {
	pass := occurrence{test: "alpha", revision: "rev-A", outcome: "pass", seconds: 9}
	for _, prior := range []occurrence{
		{test: "alpha", revision: "rev-B", outcome: "fail", seconds: 17},
		{test: "beta", revision: "rev-A", outcome: "fail", seconds: 17},
		pass,
	} {
		if got := attribute([]occurrence{prior, pass}); got != (attribution{}) {
			t.Errorf("recovery after %+v: got %+v, want zero attribution", prior, got)
		}
	}
}

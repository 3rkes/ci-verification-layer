package wasteaccountdetailed

import (
	"reflect"
	"testing"
)

type job struct {
	id                    string
	seconds               *int
	unrelated, flakyRetry bool
}

func timed(n int) *int { return &n }

func fixture() []job {
	return []job{
		{id: "build", seconds: timed(37)},
		{id: "docs-test", seconds: timed(19), unrelated: true},
		{id: "clock-retry", seconds: timed(11), flakyRetry: true},
		{id: "docs-clock-retry", seconds: timed(7), unrelated: true, flakyRetry: true},
		{id: "empty-job", seconds: timed(0)},
		{id: "untimed-test", unrelated: true},
	}
}

type ledger struct {
	observedSeconds, timedJobs, totalJobs    int
	ordinary, unrelatedOnly, retryOnly, both int
	untimed                                  []string
}

func summarize(rows []job) ledger {
	result := ledger{totalJobs: len(rows)}
	for _, row := range rows {
		if row.seconds == nil {
			result.untimed = append(result.untimed, row.id)
			continue
		}
		seconds := *row.seconds
		result.timedJobs++
		result.observedSeconds += seconds
		switch {
		case row.unrelated && row.flakyRetry:
			result.both += seconds
		case row.unrelated:
			result.unrelatedOnly += seconds
		case row.flakyRetry:
			result.retryOnly += seconds
		default:
			result.ordinary += seconds
		}
	}
	return result
}

func expected() ledger {
	return ledger{
		observedSeconds: 74, timedJobs: 5, totalJobs: 6,
		ordinary: 37, unrelatedOnly: 19, retryOnly: 11, both: 7,
		untimed: []string{"untimed-test"},
	}
}

func TestSimulatedObservedSecondsAndCoverage(t *testing.T) {
	got := summarize(fixture())
	if !reflect.DeepEqual(got, expected()) {
		t.Fatalf("simulated ledger = %+v, want %+v", got, expected())
	}
	t.Logf("simulated ledger = %+v", got)
}

func TestSameTotalRejectsWrongAssignments(t *testing.T) {
	rows := fixture()
	// Swap the labels on the unrelated-only and retry-only jobs.
	rows[1].unrelated, rows[1].flakyRetry = false, true
	rows[2].unrelated, rows[2].flakyRetry = true, false
	got := summarize(rows)
	wrong := expected()
	wrong.unrelatedOnly, wrong.retryOnly = 11, 19
	if !reflect.DeepEqual(got, wrong) || reflect.DeepEqual(got, expected()) {
		t.Fatalf("simulated negative = %+v, want %+v and a mismatch with the accepted ledger", got, wrong)
	}
	t.Logf("rejected simulated allocation = %+v", got)
}

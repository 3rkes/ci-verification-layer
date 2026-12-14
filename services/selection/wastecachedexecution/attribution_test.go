package wastecachedexecution

import "testing"

type key struct{ job, test, attempt string }
type result struct {
	key
	reportedSeconds int
	cacheHint       bool
}
type records struct {
	current  map[key]int // Independently observed runner duration.
	replayed map[key]int // Prior duration in a verified cache receipt.
}
type totals struct {
	observedSeconds, executed, cached, ambiguous int
}

func attribute(rows []result, proof records) (out totals) {
	seen := make(map[result]bool)
	for _, row := range rows {
		if seen[row] {
			continue
		}
		seen[row] = true
		seconds, current := proof.current[row.key]
		old, replay := proof.replayed[row.key]
		switch {
		case current && !replay && seconds == row.reportedSeconds:
			out.observedSeconds += seconds
			out.executed++
		case replay && !current && old == row.reportedSeconds:
			out.cached++
		default:
			out.ambiguous++
		}
	}
	return out
}

func TestCachedVersusNewExecution(t *testing.T) {
	run := result{key{"job-A", "test-A", "attempt-1"}, 17, false}
	cache := result{key{"job-B", "test-B", "attempt-2"}, 83, true}
	hint := result{key{"job-C", "test-C", "attempt-3"}, 41, true}
	proof := records{map[key]int{run.key: 17}, map[key]int{cache.key: 83}}
	for _, tc := range []struct {
		name string
		rows []result
		want totals
	}{
		{"current", []result{run}, totals{17, 1, 0, 0}},
		{"verified_cache", []result{cache}, totals{0, 0, 1, 0}},
		{"unverified_hint", []result{hint}, totals{0, 0, 0, 1}},
		{"mixed", []result{run, cache, hint}, totals{17, 1, 1, 1}},
		{"redelivery", []result{run, cache, hint, hint, run, cache}, totals{17, 1, 1, 1}},
		{"wrong_job", []result{{key{"job-B", "test-A", "attempt-1"}, 17, false}}, totals{ambiguous: 1}},
		{"wrong_test", []result{{key{"job-A", "test-B", "attempt-1"}, 17, false}}, totals{ambiguous: 1}},
		{"wrong_attempt", []result{{key{"job-A", "test-A", "attempt-2"}, 17, false}}, totals{ambiguous: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := attribute(tc.rows, proof); got != tc.want {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

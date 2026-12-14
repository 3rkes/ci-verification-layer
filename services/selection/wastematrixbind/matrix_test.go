package wastematrixbind

import (
	"slices"
	"testing"
)

type occurrence struct {
	alias, head, tree, job       string
	run, attempt, ordinal, retry int
}

type result struct {
	id      occurrence
	outcome string
}

type observation struct {
	lines    int
	complete bool
}

type row struct {
	result
	coverage *observation
}

// Only an exact occurrence can supply a row's coverage.
func report(results []result, evidence map[occurrence]observation) []row {
	var rows []row
	for _, r := range results {
		entry := row{result: r}
		if observed, ok := evidence[r.id]; ok {
			entry.coverage = &observed
		}
		rows = append(rows, entry)
	}
	return rows
}

func TestMatrixJobIdentity(t *testing.T) {
	first := occurrence{alias: "opaque-7", head: "synthetic-head", tree: "synthetic-tree", job: "exec-801", run: 17, attempt: 2, ordinal: 4}
	retry := first
	retry.retry = 1
	peer := first
	peer.job = "exec-802"
	results := []result{{first, "failed"}, {retry, "passed"}, {peer, "passed"}}

	for _, observed := range []observation{{0, false}, {3, true}} {
		got := report(results, map[occurrence]observation{first: observed})
		want := []row{{result{first, "failed"}, &observed}, {result{retry, "passed"}, nil}, {result{peer, "passed"}, nil}}
		equal := func(a, b row) bool {
			if a.coverage == nil || b.coverage == nil {
				return a.result == b.result && a.coverage == b.coverage
			}
			return a.result == b.result && *a.coverage == *b.coverage
		}
		if !slices.EqualFunc(got, want, equal) {
			t.Fatalf("observation %+v: got %+v, want %+v", observed, got, want)
		}
	}
}

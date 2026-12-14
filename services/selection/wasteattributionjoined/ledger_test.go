package wasteattributionjoined

import (
	"maps"
	"slices"
	"testing"
)

// One fictional run. A matrix cell and attempt distinguish executions of a test.
type key struct {
	test, cell string
	attempt    int
}
type execution struct {
	key     key
	seconds int
	cached  bool
}
type capture struct {
	work     []execution
	coverage map[key]string
	retryOf  map[key]key
}
type row struct {
	seconds       int
	coverage      string // Empty when no evidence matches the execution.
	verifiedRetry bool
}
type ledger struct {
	rows                        map[key]row
	observed, retry, unassigned int
}

func fictionalCapture() capture {
	a := key{"A", "linux", 1}
	retry := key{"A", "linux", 2}
	b := key{"B", "linux", 1}
	c := key{"C", "linux", 1}
	return capture{
		work:     []execution{{a, 11, false}, {retry, 5, false}, {b, 7, false}, {c, 7, true}},
		coverage: map[key]string{a: "alpha.go", retry: "alpha.go", {"B", "mac", 1}: "beta.go"},
		retryOf:  map[key]key{retry: a},
	}
}

func reconcile(in capture) ledger {
	out := ledger{rows: make(map[key]row)}
	for _, e := range in.work {
		if !e.cached {
			out.rows[e.key] = row{seconds: e.seconds, coverage: in.coverage[e.key]}
		}
	}
	for k, r := range out.rows {
		parent, linked := in.retryOf[k]
		_, observed := out.rows[parent]
		r.verifiedRetry = linked && observed && parent.test == k.test && parent.cell == k.cell && parent.attempt < k.attempt
		out.rows[k] = r
		out.observed += r.seconds
		if r.verifiedRetry {
			out.retry += r.seconds
		}
		if r.coverage == "" {
			out.unassigned += r.seconds
		}
	}
	return out
}

func TestJoinedAttributionLedger(t *testing.T) {
	want := map[key]row{
		{"A", "linux", 1}: {11, "alpha.go", false},
		{"A", "linux", 2}: {5, "alpha.go", true},
		{"B", "linux", 1}: {7, "", false},
	}
	for _, order := range []string{"original", "reverse", "retry_redelivery"} {
		t.Run(order, func(t *testing.T) {
			in := fictionalCapture()
			switch order {
			case "reverse":
				slices.Reverse(in.work)
			case "retry_redelivery":
				in.work = append(in.work, in.work[1])
			}
			got := reconcile(in)
			if !maps.Equal(got.rows, want) {
				t.Errorf("execution roster and assignments = %v, want %v", got.rows, want)
			}
			if got.observed != 23 || got.retry != 5 || got.unassigned != 7 {
				t.Errorf("observed/retry/coverage-unassigned seconds = %d/%d/%d, want 23/5/7", got.observed, got.retry, got.unassigned)
			}
		})
	}
}

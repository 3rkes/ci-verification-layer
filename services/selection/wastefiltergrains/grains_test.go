package wastefiltergrains

import "testing"

// All intervals use wall-clock seconds on the same synthetic job clock.
type interval struct{ start, end int }
type job struct {
	id       string
	window   interval
	expected []string // Independently supplied, ordered serial test manifest.
}
type receipt struct {
	parent, test string
	window       interval
}
type attribution struct {
	observed   int
	unassigned *int
}

// Receipts must match the complete ordered manifest and fit without overlap.
func reconcile(j job, receipts []receipt) attribution {
	result := attribution{observed: j.window.end - j.window.start}
	if len(receipts) != len(j.expected) {
		return result
	}
	cursor, gaps := j.window.start, 0
	for i, r := range receipts {
		if r.parent != j.id || r.test != j.expected[i] || r.window.start < cursor ||
			r.window.end <= r.window.start || r.window.end > j.window.end {
			return result
		}
		gaps += r.window.start - cursor
		cursor = r.window.end
	}
	gaps += j.window.end - cursor
	result.unassigned = &gaps
	return result
}

func TestNestedTiming(t *testing.T) {
	j := job{"job-A", interval{100, 160}, []string{"alpha", "beta"}}
	alpha := receipt{"job-A", "alpha", interval{105, 120}}
	beta := receipt{"job-A", "beta", interval{130, 150}}

	for _, tc := range []struct {
		name     string
		receipts []receipt
		complete bool
	}{
		{"complete", []receipt{alpha, beta}, true},
		{"missing_beta", []receipt{alpha}, false},
		{"overlap", []receipt{alpha, {"job-A", "beta", interval{115, 135}}}, false},
		{"foreign_job", []receipt{alpha, {"job-B", "beta", beta.window}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := reconcile(j, tc.receipts)
			if got.observed != 60 {
				t.Fatalf("observed %d seconds, want 60", got.observed)
			}
			if tc.complete {
				if got.unassigned == nil {
					t.Fatal("missing unassigned time")
				}
				if *got.unassigned != 25 {
					t.Fatalf("unassigned %d seconds, want 25", *got.unassigned)
				}
			} else if got.unassigned != nil {
				t.Fatalf("unassigned %d seconds, want withheld", *got.unassigned)
			}
		})
	}
}

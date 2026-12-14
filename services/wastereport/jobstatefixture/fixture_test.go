package jobstatefixture

import "testing"

// All offsets are seconds on the same synthetic clock. A nil endpoint is absent.
type observation struct {
	job, terminal string
	start, end    *int
}

func second(n int) *int { return &n }

type evidence struct {
	terminal string
	start, end *int
	conflict bool
}

// Merge only observations of one job. Conflicts persist across later deliveries.
func (e *evidence) merge(o observation) {
	if e.terminal != "" && e.terminal != o.terminal {
		e.conflict = true
	}
	e.terminal = o.terminal
	e.start = e.endpoint(e.start, o.start)
	e.end = e.endpoint(e.end, o.end)
}

func (e *evidence) endpoint(known, incoming *int) *int {
	if incoming == nil {
		return known
	}
	if known != nil && *known != *incoming {
		e.conflict = true
	}
	return incoming
}

type counts struct {
	jobs, notRun, started, measured, zero, unknown, conflicts, seconds int
}

func reconcile(rows []observation) counts {
	jobs := make(map[string]evidence)
	for _, o := range rows {
		e := jobs[o.job]
		e.merge(o)
		jobs[o.job] = e
	}
	c := counts{jobs: len(jobs)}
	for _, e := range jobs {
		if e.start != nil {
			c.started++
		}
		switch {
		case e.conflict:
			c.conflicts++
			c.unknown++
		case e.terminal == "not-run":
			c.notRun++
		case e.start == nil || e.end == nil || *e.end < *e.start:
			c.unknown++
		default:
			duration := *e.end - *e.start
			c.measured++
			c.seconds += duration
			if duration == 0 {
				c.zero++
			}
		}
	}
	return c
}

func TestReconciliation(t *testing.T) {
	base := []observation{
		{"fake-skip", "not-run", nil, nil},
		{"fake-zero", "completed", second(1), second(1)},
		{"fake-cancel", "canceled", second(2), second(12)},
		{"fake-timeout", "timed-out", second(3), second(23)},
		{"fake-missing", "completed", second(4), nil},
	}
	completion := observation{"fake-missing", "completed", second(4), second(11)}
	cancellation := observation{"fake-missing", "canceled", second(4), second(13)}
	for _, tc := range []struct {
		name string
		later []observation
		want counts
	}{
		{"base", nil, counts{5, 1, 4, 3, 1, 1, 0, 30}},
		{"compatible", []observation{completion}, counts{5, 1, 4, 4, 1, 0, 0, 37}},
		{"contradictory", []observation{completion, cancellation}, counts{5, 1, 4, 3, 1, 1, 1, 30}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows := append(append([]observation{}, base...), tc.later...)
			// Replay every delivery and reverse the order to check idempotence and ordering.
			rows = append(rows, rows...)
			for pass := 0; pass < 2; pass++ {
				if got := reconcile(rows); got != tc.want {
					t.Fatalf("got %+v, want %+v", got, tc.want)
				}
				for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
					rows[i], rows[j] = rows[j], rows[i]
				}
			}
		})
	}
}

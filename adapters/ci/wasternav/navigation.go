// Package wasternav exercises a two-page synthetic report fixture in memory.
package wasternav

import "math"

const (
	route  = "fixture-origin/fixture-repo/report/"
	first  = route + "sheet-one"
	second = route + "sheet-two"
)

// A nil continuation means the fixture explicitly marks this page as terminal.
type page struct {
	rows int
	next *string
}

type recorder struct {
	pages    map[string]page
	requests []string
}

func (r *recorder) read(key string) (page, bool) {
	r.requests = append(r.requests, key)
	p, ok := r.pages[key]
	return p, ok
}

type syntheticResult struct {
	state      string
	diagnostic string
	total      *int
}

func collect(r *recorder) syntheticResult {
	key := first
	total := 0
	for {
		p, ok := r.read(key)
		if !ok {
			return syntheticResult{state: "partial", diagnostic: "fixture page unavailable"}
		}
		if p.rows < 0 || p.rows > math.MaxInt-total {
			return syntheticResult{state: "partial", diagnostic: "invalid row count"}
		}
		total += p.rows
		if p.next == nil {
			return syntheticResult{state: "exhausted", total: &total}
		}
		if key != first || *p.next != "sheet-two" {
			return syntheticResult{state: "partial", diagnostic: "continuation rejected"}
		}
		key = second
	}
}

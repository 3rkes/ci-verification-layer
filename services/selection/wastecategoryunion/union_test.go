package wastecategoryunion

import "testing"

// Missing evidence for an occurrence reads as unknown in either map.
type verdict uint8

const (
	unknown verdict = iota
	no
	yes
)

type occurrence struct {
	test    string
	attempt int
}

type projection struct {
	flaky, unrelated, intersection, union verdict
}

func classify(id occurrence, flaky, unrelated map[occurrence]verdict) projection {
	f, u := flaky[id], unrelated[id]
	p := projection{flaky: f, unrelated: u}
	if f == yes && u == yes {
		p.intersection = yes
	} else if f == no || u == no {
		p.intersection = no
	}
	if f == yes || u == yes {
		p.union = yes
	} else if f == no && u == no {
		p.union = no
	}
	return p
}

// The presence flag distinguishes a measured subtotal of zero from no measured work.
type subtotal struct {
	seconds  int
	measured bool
}

func verifiedSeconds(observed map[occurrence]int, flaky, unrelated map[occurrence]verdict) [4]subtotal {
	var totals [4]subtotal
	for id, seconds := range observed {
		p := classify(id, flaky, unrelated)
		for i, v := range [...]verdict{p.flaky, p.unrelated, p.intersection, p.union} {
			if v == yes {
				totals[i].seconds += seconds
				totals[i].measured = true
			}
		}
	}
	return totals
}

func TestSyntheticWasteCategoryUnion(t *testing.T) {
	a, retry := occurrence{"A", 1}, occurrence{"A", 2}
	b, c := occurrence{"B", 1}, occurrence{"C", 1}
	observed := map[occurrence]int{a: 4, retry: 6, b: 8, c: 10}
	flaky := map[occurrence]verdict{a: yes, retry: no, b: yes, c: no}
	unrelated := map[occurrence]verdict{a: no, retry: yes, b: yes, c: no}
	want := [4]subtotal{{12, true}, {14, true}, {8, true}, {18, true}}
	if got := verifiedSeconds(observed, flaky, unrelated); got != want {
		t.Fatalf("synthetic test-work seconds: got %+v, want %+v", got, want)
	}

	for _, tc := range []struct {
		name string
		f, u verdict
		want projection
	}{
		{"flaky with unknown relation", yes, unknown, projection{yes, unknown, unknown, yes}},
		{"unrelated with unknown flakiness", unknown, yes, projection{unknown, yes, unknown, yes}},
		{"unclassified", unknown, unknown, projection{}},
		{"negative with unknown relation", no, unknown, projection{no, unknown, no, unknown}},
		{"neither", no, no, projection{no, no, no, no}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, u := map[occurrence]verdict{retry: yes}, map[occurrence]verdict{retry: yes}
			if tc.f != unknown {
				f[a] = tc.f
			}
			if tc.u != unknown {
				u[a] = tc.u
			}
			if got := classify(a, f, u); got != tc.want {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
	t.Run("measured zero and absent measurement", func(t *testing.T) {
		f := map[occurrence]verdict{a: yes, retry: yes}
		got := verifiedSeconds(map[occurrence]int{a: 0}, f, nil)
		want := [4]subtotal{{0, true}, {}, {}, {0, true}}
		if got != want {
			t.Fatalf("got %+v, want %+v", got, want)
		}
		if got := verifiedSeconds(nil, f, nil); got != ([4]subtotal{}) {
			t.Fatalf("absent measurements: %+v", got)
		}
	})
}

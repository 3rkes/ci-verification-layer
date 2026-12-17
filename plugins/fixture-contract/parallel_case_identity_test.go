package contract

import "testing"

func TestDistinctFailuresAtSameOrdinal(t *testing.T) {
	const c = "civ_33333333333333333333333333333333"
	v := trust(t)
	v.Catalog[c] = "skipped"
	v.Attempts = []outcome{
		{key{a, 1}, "failed"},
		{key{b, 1}, "failed"},
		{key{c, 1}, "error"},
	}

	catalog := collected()
	catalog[c] = "skipped"
	a1, b1, c1 := row(a, 1, "failed"), row(b, 1, "failed"), row(c, 1, "error")
	// row supplies the same timestamp and duration for both skipped cases.
	shared := []string{"src/shared.py"}
	b1.Coverage, c1.Coverage = &shared, &shared

	verify := func(t *testing.T, events []event, complete bool) {
		t.Helper()
		got := reconcile(v, job(), catalog, events)
		want := []key{{b, 1}}
		if complete {
			want = append(want, key{c, 1})
		}
		check(t, got, complete, want...)
		for _, k := range want {
			expected := outcome{k, "failed"}
			if k.ID == c {
				expected.Result = "error"
			}
			if actual := got.confirmed[k].outcome; actual != expected {
				t.Fatalf("confirmed %+v, want %+v", actual, expected)
			}
		}
	}

	for _, order := range []string{"ABC", "ACB", "BAC", "BCA", "CAB", "CBA"} {
		t.Run(order, func(t *testing.T) {
			byCase := map[rune]event{'A': a1, 'B': b1, 'C': c1}
			var events []event
			var cIndex int
			for i, id := range order {
				events = append(events, byCase[id])
				if id == 'C' {
					cIndex = i
				}
			}
			verify(t, events, true)
			verify(t, append(events, events...), true)

			// A duplicate preserves the row count but cannot stand in for C1.
			events[cIndex] = b1
			verify(t, events, false)
			events[cIndex] = c1
			verify(t, events, true)
		})
	}
}

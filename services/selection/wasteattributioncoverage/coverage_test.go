package wasteattributioncoverage

import "testing"

type occurrence struct {
	job, test string
	attempt   int
}

type classification uint8

const (
	unknown classification = iota
	covered
	disjoint
)

type observation struct {
	id    occurrence
	state classification
}

type counts struct {
	total, covered, disjoint, unknown, absent int
}

func reconcile(roster []occurrence, rows []observation) counts {
	seen := make(map[occurrence]classification)
	for _, row := range rows {
		state, exists := seen[row.id]
		if exists && state != row.state {
			seen[row.id] = unknown
		} else {
			seen[row.id] = row.state
		}
	}
	result := counts{total: len(roster)}
	for _, id := range roster {
		state, observed := seen[id]
		switch {
		case !observed:
			result.absent++
		case state == covered:
			result.covered++
		case state == disjoint:
			result.disjoint++
		default:
			result.unknown++
		}
	}
	return result
}

func (c counts) complete() bool {
	return c.total > 0 && c.covered+c.disjoint == c.total
}

func TestExactOccurrenceCoverage(t *testing.T) {
	first := occurrence{"unit", "TestAlpha", 1}
	retry := occurrence{"unit", "TestAlpha", 2}
	otherJob := occurrence{"integration", "TestAlpha", 1}
	last := occurrence{"unit", "TestBeta", 1}
	foreign := occurrence{"integration", "TestAlpha", 2}
	roster := []occurrence{first, retry, otherJob, last}

	for _, tc := range []struct {
		name                           string
		rows                           []observation
		want                           counts
		complete, verifiedZeroDisjoint bool
	}{
		{"mixed", []observation{{first, covered}, {first, covered}, {retry, disjoint}, {otherJob, unknown}, {foreign, covered}}, counts{4, 1, 1, 1, 1}, false, false},
		{"absent", nil, counts{4, 0, 0, 0, 4}, false, false},
		{"partial zero", []observation{{first, covered}}, counts{4, 1, 0, 0, 3}, false, false},
		{"all observed with conflict", []observation{{first, covered}, {first, disjoint}, {first, covered}, {retry, covered}, {otherJob, covered}, {last, covered}}, counts{4, 3, 0, 1, 0}, false, false},
		{"verified zero disjoint", []observation{{first, covered}, {retry, covered}, {otherJob, covered}, {last, covered}}, counts{4, 4, 0, 0, 0}, true, true},
		{"complete with disjoint", []observation{{first, covered}, {retry, disjoint}, {otherJob, covered}, {last, covered}}, counts{4, 3, 1, 0, 0}, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := reconcile(roster, tc.rows)
			if got != tc.want || got.covered+got.disjoint+got.unknown+got.absent != len(roster) {
				t.Fatalf("counts %+v, want %+v for roster of %d", got, tc.want, len(roster))
			}
			complete := got.complete()
			zero := complete && got.disjoint == 0
			if complete != tc.complete || zero != tc.verifiedZeroDisjoint {
				t.Fatalf("complete=%t verifiedZeroDisjoint=%t, want %t %t", complete, zero, tc.complete, tc.verifiedZeroDisjoint)
			}
		})
	}
}

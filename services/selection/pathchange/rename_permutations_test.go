package pathchange_test

import (
	"fmt"
	"slices"
	"testing"

	pc "github.com/3rkes/ci-verification-layer/services/selection/pathchange"
)

// Only the five mixed records move. The long prefix stays fixed.
func eachRenameOrder(visit func([5]int)) {
	order := [5]int{0, 1, 2, 3, 4}
	var permute func(int)
	permute = func(start int) {
		if start == len(order) {
			visit(order)
			return
		}
		for i := start; i < len(order); i++ {
			order[start], order[i] = order[i], order[start]
			permute(start + 1)
			order[start], order[i] = order[i], order[start]
		}
	}
	permute(0)
}

func TestRenameBatchPermutations(t *testing.T) {
	records := [5]pc.Change{
		{Status: pc.Renamed, OldPath: "src/A", Path: "dst/B"},
		{Status: pc.Renamed, OldPath: "src/a", Path: "dst/b"},
		{Status: pc.Added, Path: "added"},
		{Status: pc.Deleted, Path: "deleted"},
		{Status: pc.Modified, Path: "modified"},
	}
	expected := [5]pc.Pair{
		{Before: "src/A", After: "dst/B"},
		{Before: "src/a", After: "dst/b"},
		{After: "added"},
		{Before: "deleted"},
		{Before: "modified", After: "modified"},
	}
	eachRenameOrder(func(order [5]int) {
		var input [5]pc.Change
		var want [5]pc.Pair
		for i, k := range order {
			input[i], want[i] = records[k], expected[k]
		}
		before := input
		got, err := pc.Validate(input[:])
		if input != before {
			t.Fatalf("order %v: input changed from %v to %v", order, before, input)
		}
		if err != nil || !slices.Equal(got, want[:]) {
			t.Fatalf("order %v: got %v, %v; want %v, nil", order, got, err, want)
		}
	})
}

func TestRenameBatchCollisionAtomicity(t *testing.T) {
	var prefix [128]pc.Change
	for i := range prefix {
		prefix[i] = pc.Change{Status: pc.Modified, Path: fmt.Sprintf("prefix/%d", i)}
	}
	for _, tc := range []struct{ name, from, to string }{
		{"source-source", "a", "c"},
		{"destination-destination", "c", "b"},
		{"destination-source", "b", "c"},
		{"source-destination", "c", "a"},
		{"swap", "b", "a"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			records := [5]pc.Change{
				{Status: pc.Renamed, OldPath: "a", Path: "b"},
				{Status: pc.Renamed, OldPath: tc.from, Path: tc.to},
				{Status: pc.Added, Path: "added"},
				{Status: pc.Deleted, Path: "deleted"},
				{Status: pc.Modified, Path: "modified"},
			}
			eachRenameOrder(func(order [5]int) {
				for _, n := range []int{0, len(prefix)} {
					input := make([]pc.Change, n+len(order))
					copy(input, prefix[:n])
					for i, k := range order {
						input[n+i] = records[k]
					}
					before := slices.Clone(input)
					got, err := pc.Validate(input)
					if !slices.Equal(input, before) {
						t.Fatalf("prefix %d order %v: input mutated", n, order)
					}
					if err == nil || got != nil {
						t.Fatalf("prefix %d order %v: got %#v, %v; want nil pairs and error", n, order, got, err)
					}
				}
			})
		})
	}
}

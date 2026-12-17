package reasonevidence

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func runIDRuneLimitCases(t *testing.T, check func(*testing.T, string, string, bool)) {
	for _, pattern := range []struct {
		name, pair string
	}{
		{"multibyte", "界界"},
		{"combining", "e\u0301"},
	} {
		for _, tc := range []struct {
			count  int
			reject bool
		}{
			{1023, false},
			{1024, false},
			{1025, true},
		} {
			t.Run(fmt.Sprintf("%s/%d", pattern.name, tc.count), func(t *testing.T) {
				// Each pair contributes two code points, even when displayed as one.
				n := tc.count - 1
				prefix := strings.Repeat(pattern.pair, n/2) + strings.Repeat("界", n%2)
				first, second := prefix+"甲", prefix+"乙"
				if len(first) <= 1024 || len(second) <= 1024 {
					t.Fatal("both IDs must exceed 1024 bytes")
				}
				check(t, first, second, tc.reject)
			})
		}
	}
}

func requireRuneLimitReason(t *testing.T, store *Memory, decision DecisionID, id TestID, want Reason) {
	t.Helper()
	got, err := store.Lookup(decision, id)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("Lookup = %+v, %v; want %+v, nil", got, err, want)
	}
}

func requireRuneLimitMissing(t *testing.T, store *Memory, decision DecisionID, id TestID) {
	t.Helper()
	got, err := store.Lookup(decision, id)
	if !errors.Is(err, ErrFullSuite) || got != (Reason{}) {
		t.Fatalf("Lookup = %+v, %v; want empty reason and ErrFullSuite", got, err)
	}
}

func TestMemoryDecisionIDRuneLimit(t *testing.T) {
	runIDRuneLimitCases(t, func(t *testing.T, first, second string, reject bool) {
		var store Memory
		const id TestID = "test"
		a, b := DecisionID(first), DecisionID(second)
		err := store.Save(a, []TestID{id}, map[TestID]Reason{id: outside})
		if reject {
			if !errors.Is(err, ErrFullSuite) {
				t.Fatalf("oversized decision Save = %v; want ErrFullSuite", err)
			}
			requireRuneLimitMissing(t, &store, a, id)
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		if err := store.Save(b, []TestID{id}, map[TestID]Reason{id: scored(0.25)}); err != nil {
			t.Fatal(err)
		}
		requireRuneLimitReason(t, &store, a, id, Reason{Rule: OutsideGraph})
		requireRuneLimitReason(t, &store, b, id, scored(0.25))
	})
}

func TestMemoryTestIDRuneLimit(t *testing.T) {
	runIDRuneLimitCases(t, func(t *testing.T, first, second string, reject bool) {
		var store Memory
		const decision DecisionID = "decision"
		a, b := TestID(first), TestID(second)
		if reject {
			// Use the valid 1024-code-point prefix as the first sibling.
			a = TestID(strings.TrimSuffix(first, "甲"))
			err := store.Save(decision, []TestID{a, b}, map[TestID]Reason{a: outside, b: scored(0.25)})
			if !errors.Is(err, ErrFullSuite) {
				t.Fatalf("oversized last test Save = %v; want ErrFullSuite", err)
			}
			requireRuneLimitMissing(t, &store, decision, a)
			requireRuneLimitMissing(t, &store, decision, b)
			b = "corrected"
		}
		if err := store.Save(decision, []TestID{a, b}, map[TestID]Reason{a: outside, b: scored(0.25)}); err != nil {
			t.Fatal(err)
		}
		requireRuneLimitReason(t, &store, decision, a, Reason{Rule: OutsideGraph})
		requireRuneLimitReason(t, &store, decision, b, scored(0.25))
	})
}

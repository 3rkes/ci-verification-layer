package wasteevidenceasof

import (
	"reflect"
	"sort"
	"testing"
)

const scope = "fictional-run"

type observation struct {
	key     string
	seconds int
}

type receipt struct {
	scope, key, id, replaces, label string
	event, received                 int
}

type row struct {
	observation
	label string
}

// Receipts have unique IDs. An ambiguous chain stays unresolved in this fixture.
func labelAt(key string, cutoff int, receipts []receipt) string {
	var eligible []receipt
	for _, r := range receipts {
		if r.scope == scope && r.key == key && r.received <= cutoff {
			eligible = append(eligible, r)
		}
	}
	sort.Slice(eligible, func(i, j int) bool { return eligible[i].received < eligible[j].received })
	head, label := "", "unknown"
	for i, r := range eligible {
		if i > 0 && r.received == eligible[i-1].received {
			return "unknown"
		}
		if r.replaces != head {
			return "unknown"
		}
		head, label = r.id, r.label
	}
	return label
}

func capture(observed []observation, cutoff int, receipts []receipt) []row {
	var rows []row
	for _, o := range observed {
		rows = append(rows, row{o, labelAt(o.key, cutoff, receipts)})
	}
	return rows
}

func TestReceiptCutoff(t *testing.T) {
	observed := []observation{{"late", 11}, {"revised", 7}, {"implicit", 5}, {"wrong", 13}, {"tie", 3}}
	first := []receipt{
		{scope, "revised", "a", "", "flake", 7, 10},
		{scope, "implicit", "b", "", "flake", 7, 9},
		{scope, "wrong", "c", "", "flake", 7, 8},
	}
	later := append(append([]receipt(nil), first...),
		receipt{scope, "late", "d", "", "unrelated", 4, 20},
		receipt{scope, "revised", "e", "a", "unrelated", 12, 20},
		receipt{scope, "implicit", "f", "", "unrelated", 12, 18},
		receipt{scope, "wrong", "g", "a", "unrelated", 12, 18},
		receipt{"other", "late", "outside", "", "flake", 2, 3},
		receipt{scope, "unobserved", "extra", "", "flake", 2, 3},
		receipt{scope, "tie", "h", "", "flake", 8, 19},
		receipt{scope, "tie", "i", "", "unrelated", 8, 19},
	)
	early := []row{{observation{"late", 11}, "unknown"}, {observation{"revised", 7}, "flake"}, {observation{"implicit", 5}, "flake"}, {observation{"wrong", 13}, "flake"}, {observation{"tie", 3}, "unknown"}}
	final := []row{{observation{"late", 11}, "unrelated"}, {observation{"revised", 7}, "unrelated"}, {observation{"implicit", 5}, "unknown"}, {observation{"wrong", 13}, "unknown"}, {observation{"tie", 3}, "unknown"}}
	check := func(t *testing.T, cutoff int, receipts []receipt, want []row) {
		t.Helper()
		if got := capture(observed, cutoff, receipts); !reflect.DeepEqual(got, want) {
			t.Fatalf("cutoff %d: got %+v, want %+v", cutoff, got, want)
		}
	}
	t.Run("initial", func(t *testing.T) { check(t, 10, first, early) })
	t.Run("early_after_late_receipt", func(t *testing.T) { check(t, 10, later, early) })
	t.Run("later", func(t *testing.T) { check(t, 20, later, final) })
	t.Run("later_reversed", func(t *testing.T) {
		reversed := append([]receipt(nil), later...)
		for i, j := 0, len(reversed)-1; i < j; i, j = i+1, j-1 {
			reversed[i], reversed[j] = reversed[j], reversed[i]
		}
		check(t, 20, reversed, final)
	})
}

// Package orderfixture compares repository-owned synthetic rename evidence.
package orderfixture

import (
	"bytes"
	"encoding/json"
	"slices"
	"testing"
)

type binding struct{ Repo, Revision, Runner, Inventory string }
type rename struct {
	ID, Old, New string
	Binding      binding
}

var trusted = binding{"toy/repo", "toy-head", "toy-runner", "toy-inventory"}

// A nil comparison requires the full suite. This stand-in has no selector wiring.
func canonical(rows []rename) []byte {
	if len(rows) == 0 {
		return nil
	}
	byID := make(map[string]rename)
	sources, destinations := make(map[string]string), make(map[string]string)
	for _, row := range rows {
		if row.Binding != trusted || row.ID == "" || row.Old == "" || row.New == "" {
			return nil
		}
		if prior, ok := byID[row.ID]; ok && prior != row {
			return nil
		}
		if id, ok := sources[row.Old]; ok && id != row.ID {
			return nil
		}
		if id, ok := destinations[row.New]; ok && id != row.ID {
			return nil
		}
		byID[row.ID] = row
		sources[row.Old], destinations[row.New] = row.ID, row.ID
	}
	ids := make([]string, 0, len(byID))
	for id := range byID {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	ordered := make([]rename, 0, len(ids))
	for _, id := range ids {
		ordered = append(ordered, byID[id])
	}
	data, err := json.Marshal(ordered)
	if err != nil {
		return nil
	}
	return data
}

func TestEquivalentPermutations(t *testing.T) {
	a := rename{"A", "Src/A.go", "Dst/A.go", trusted}
	b := rename{"a", "src/a.go", "dst/a.go", trusted}
	c := rename{"b", "old name", "new name", trusted}
	want, err := json.Marshal([]rename{a, b, c})
	if err != nil {
		t.Fatal(err)
	}
	for _, rows := range [][]rename{{a, b, c}, {a, c, b}, {b, a, c}, {b, c, a}, {c, a, b}, {c, b, a}, {c, b, a, b}} {
		if got := canonical(rows); !bytes.Equal(got, want) {
			t.Fatalf("canonical input = %s, want %s", got, want)
		}
	}
}

func TestRenameDirection(t *testing.T) {
	forward := rename{"toy", "old", "new", trusted}
	reverse := forward
	reverse.Old, reverse.New = forward.New, forward.Old
	a, b := canonical([]rename{forward}), canonical([]rename{reverse})
	if a == nil || b == nil || bytes.Equal(a, b) {
		t.Fatalf("direction lost: %s and %s", a, b)
	}
}

func TestAmbiguityRequiresFullSuite(t *testing.T) {
	first := rename{"a", "old", "new", trusted}
	other := trusted
	other.Revision = "toy-other-head"
	for name, second := range map[string]rename{
		"conflicting-duplicate":            {"a", "elsewhere", "different", trusted},
		"one-source-two-targets":           {"b", "old", "different", trusted},
		"two-sources-one-target":           {"b", "elsewhere", "new", trusted},
		"differing-binding":                {"b", "elsewhere", "different", other},
		"duplicate-with-different-binding": {"a", "old", "new", other},
	} {
		t.Run(name, func(t *testing.T) {
			for _, rows := range [][]rename{{first, second}, {second, first}} {
				if got := canonical(rows); got != nil {
					t.Fatalf("expected full suite, got %s", got)
				}
			}
		})
	}
}

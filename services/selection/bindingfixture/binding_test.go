// Package bindingfixture exercises a synthetic decision without executing a selection.
package bindingfixture

import "testing"

type binding struct {
	repo, revision, runner, inventory string
}

type skip struct {
	id, reason string
}

type decision struct {
	binding  binding
	selected []string
	skipped  []skip
}

// The trusted context and inventory are fixture-owned, independent of the proposal.
var trusted = binding{"toy/repo", "toy-head-2", "toy-runner", "toy-suite-v2"}

func validDecision() decision {
	return decision{
		binding:  trusted,
		selected: []string{"alpha"},
		skipped:  []skip{{"beta", "toy-rule:unaffected"}},
	}
}

// A false result means the fixture requires the full suite.
func acceptsPartition(d decision) bool {
	if d.binding != trusted || len(d.selected) == 0 {
		return false
	}
	remaining := map[string]bool{"alpha": true, "beta": true}
	for _, id := range d.selected {
		if !remaining[id] {
			return false
		}
		delete(remaining, id)
	}
	for _, s := range d.skipped {
		if !remaining[s.id] || s.reason != "toy-rule:unaffected" {
			return false
		}
		delete(remaining, s.id)
	}
	return len(remaining) == 0
}

func TestKnownPartition(t *testing.T) {
	if !acceptsPartition(validDecision()) {
		t.Fatal("complete bound toy partition was rejected")
	}
}

func TestRejectBinding(t *testing.T) {
	for _, tc := range []struct {
		name  string
		field func(*binding) *string
		wrong string
	}{
		{"repo", func(b *binding) *string { return &b.repo }, "toy/other"},
		{"revision", func(b *binding) *string { return &b.revision }, "toy-head-1"},
		{"runner", func(b *binding) *string { return &b.runner }, "other-runner"},
		{"inventory", func(b *binding) *string { return &b.inventory }, "toy-suite-v1"},
	} {
		for name, value := range map[string]string{"missing": "", "mismatch": tc.wrong} {
			t.Run(tc.name+"/"+name, func(t *testing.T) {
				d := validDecision()
				*tc.field(&d.binding) = value
				if acceptsPartition(d) {
					t.Fatal("unbound decision accepted")
				}
			})
		}
	}
}

func TestRejectPartition(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*decision)
	}{
		{"all-skipped-with-valid-reasons", func(d *decision) {
			d.selected = nil
			d.skipped = append(d.skipped, skip{"alpha", "toy-rule:unaffected"})
		}},
		{"missing-selected", func(d *decision) { d.selected = nil }},
		{"missing-skipped", func(d *decision) { d.skipped = nil }},
		{"duplicate-selected", func(d *decision) { d.selected = append(d.selected, "alpha") }},
		{"duplicate-skipped", func(d *decision) { d.skipped = append(d.skipped, d.skipped[0]) }},
		{"overlap", func(d *decision) { d.selected = append(d.selected, "beta") }},
		{"foreign-selected", func(d *decision) { d.selected[0] = "foreign" }},
		{"foreign-skipped", func(d *decision) { d.skipped[0].id = "foreign" }},
		{"empty-selected-id", func(d *decision) { d.selected[0] = "" }},
		{"empty-skipped-id", func(d *decision) { d.skipped[0].id = "" }},
		{"missing-reason", func(d *decision) { d.skipped[0].reason = "" }},
		{"blank-reason", func(d *decision) { d.skipped[0].reason = " " }},
		{"unknown-reason", func(d *decision) { d.skipped[0].reason = "unknown" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := validDecision()
			tc.change(&d)
			if acceptsPartition(d) {
				t.Fatal("invalid partition accepted")
			}
		})
	}
}

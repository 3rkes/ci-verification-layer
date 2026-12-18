package inventory

import (
	"maps"
	"testing"
)

func TestBlockInventory(t *testing.T) {
	a := Block{"sample.go", 2, 1, 4, 2, 2}
	b := Block{"sample.go", 6, 1, 7, 2, 1}
	expected := map[Block]struct{}{a: {}, b: {}}
	hit := Measurement{Block{"sample.go", 2, 1, 4, 2, 2}, 3}
	zero := Measurement{Block{"sample.go", 6, 1, 7, 2, 1}, 0}
	shifted := Measurement{Block{"sample.go", 6, 1, 7, 3, 1}, 1}
	changed := Measurement{Block{"sample.go", 6, 1, 7, 2, 2}, 1}
	foreign := Measurement{Block{"other.go", 6, 1, 7, 2, 1}, 1}
	onlyA := map[Block]bool{a: true}

	for _, tc := range []struct {
		name     string
		profile  []Measurement
		complete bool
		verified map[Block]bool
	}{
		{"reordered", []Measurement{zero, hit}, true, onlyA},
		{"measured-empty", []Measurement{{a, 0}, zero}, true, nil},
		{"missing-zero-count", []Measurement{hit}, false, onlyA},
		{"duplicate-replacing-peer", []Measurement{hit, hit}, false, onlyA},
		{"shifted-endpoint", []Measurement{hit, shifted}, false, onlyA},
		{"changed-statement-count", []Measurement{hit, changed}, false, onlyA},
		{"foreign-block", []Measurement{hit, foreign}, false, onlyA},
		{"extra-foreign-block", []Measurement{hit, zero, foreign}, false, onlyA},
		{"absent-profile", nil, false, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Observe(expected, tc.profile)
			if got.Complete != tc.complete || !maps.Equal(got.Verified, tc.verified) {
				t.Fatalf("got %+v, want complete=%t verified=%v", got, tc.complete, tc.verified)
			}
		})
	}
}

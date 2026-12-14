package wasteunitboundary

import (
	"math"
	"testing"
)

type duration struct {
	value int64
	unit  string
}

// milliseconds returns true only for an exactly representable duration.
func (d duration) milliseconds() (int64, bool) {
	if d.value < 0 {
		return 0, false
	}
	switch d.unit {
	case "ms":
		return d.value, true
	case "s":
		if d.value <= math.MaxInt64/1000 {
			return d.value * 1000, true
		}
	case "us":
		if d.value%1000 == 0 {
			return d.value / 1000, true
		}
	}
	return 0, false
}

type observation struct {
	name                string
	measured, reference duration
}

func (o observation) verified() (int64, bool) {
	measured, mok := o.measured.milliseconds()
	reference, rok := o.reference.milliseconds()
	if !mok || !rok || measured != reference {
		return 0, false
	}
	return measured, true
}

func TestMixedUnitRoster(t *testing.T) {
	rows := []observation{
		{"same number", duration{2, "ms"}, duration{2, "s"}},
		{"exact seconds", duration{2, "s"}, duration{2000, "ms"}},
		{"exact microseconds", duration{3000, "us"}, duration{3, "ms"}},
		{"measured zero", duration{0, "ms"}, duration{0, "s"}},
		{"unknown", duration{0, "ticks"}, duration{0, "ms"}},
		{"missing", duration{0, "ms"}, duration{0, ""}},
		{"fraction", duration{1500, "us"}, duration{1, "ms"}},
		{"overflow", duration{math.MaxInt64/1000 + 1, "s"}, duration{0, "ms"}},
	}
	want := map[string]int64{"exact seconds": 2000, "exact microseconds": 3, "measured zero": 0}
	var subtotal int64
	for _, row := range rows {
		ms, ok := row.verified()
		expected, accepted := want[row.name]
		if ok != accepted || (ok && ms != expected) {
			t.Errorf("%s: got (%d, %t), want (%d, %t)", row.name, ms, ok, expected, accepted)
		}
		if ok {
			subtotal += ms
		}
	}
	if subtotal != 2003 {
		t.Errorf("verified subtotal = %d ms, want 2003 ms", subtotal)
	}
}

func TestExactConversionBoundaries(t *testing.T) {
	const limit = math.MaxInt64 / 1000
	for _, tc := range []struct {
		d  duration
		ms int64
		ok bool
	}{
		{duration{limit, "s"}, limit * 1000, true},
		{duration{limit + 1, "s"}, 0, false},
		{duration{999, "us"}, 0, false},
		{duration{1000, "us"}, 1, true},
		{duration{-1, "ms"}, 0, false},
	} {
		if ms, ok := tc.d.milliseconds(); ms != tc.ms || ok != tc.ok {
			t.Errorf("%v: got (%d, %t), want (%d, %t)", tc.d, ms, ok, tc.ms, tc.ok)
		}
	}
}

package rationalminutes_test

import (
	"testing"

	"github.com/3rkes/ci-verification-layer/services/wastereport/rationalminutes"
)

func TestNanosecondsExact(t *testing.T) {
	for _, tc := range []struct{ name, minutes, want string }{
		{"Subtotal", "19/2", "570000000000"},
		{"OneTick", "1/60000000", "1000"},
		{"MeasuredZero", "0", "0"},
		{"WideReducedFraction", "9007199254740997/60000000", "9007199254740997000"},
		{"BeyondInt64", "1000000000", "60000000000000000000"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := rationalminutes.Nanoseconds(tc.minutes)
			if err != nil || got == nil || got.String() != tc.want {
				t.Fatalf("Nanoseconds(%q) = (%v, %v), want (%s, nil)", tc.minutes, got, err, tc.want)
			}
		})
	}
}

func TestNanosecondsRefuses(t *testing.T) {
	for _, input := range []string{
		"1/120000000", "1/7", "1/0", "0/0", "1/-2", "-1", "+1", "",
		" 1", "1\n", "1.5", "1e2", "0x10", "01", "1/02", "2/4", "2/1",
		"0/2", "1/", "/2", "1/2/3", "1_000", "１",
	} {
		t.Run(input, func(t *testing.T) {
			got, err := rationalminutes.Nanoseconds(input)
			if err == nil || got != nil {
				t.Fatalf("Nanoseconds(%q) = (%v, %v), want nil and an error", input, got, err)
			}
		})
	}
}

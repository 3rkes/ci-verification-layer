package durationexact_test

import (
	"math"
	"testing"
	"time"

	"github.com/3rkes/ci-verification-layer/services/wastereport/durationexact"
)

type endpoint = durationexact.Endpoint

func TestFourCenturiesPlusOneNanosecond(t *testing.T) {
	at := func(year int, ns int64) endpoint {
		return endpoint{Seconds: time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC).Unix(), Nanoseconds: ns}
	}
	// The Gregorian cycle is 146097 days.
	const want = "12622780800000000001"
	got, err := durationexact.Between(at(1800, 0), at(2200, 1), want)
	if err != nil || got != want {
		t.Fatalf("got %q, %v, want %s", got, err, want)
	}
	if got, err := durationexact.Between(at(1800, 0), at(2200, 1), "12622780800000000000"); err == nil || got != "" {
		t.Fatalf("over-limit interval returned %q, %v", got, err)
	}
}

func TestAdjacentAboveFloatPrecision(t *testing.T) {
	for i, want := range []string{"9007199254740993", "9007199254740994"} {
		got, err := durationexact.Add("9007199254740992", []string{"1", "2"}[i], want)
		if err != nil || got != want {
			t.Fatalf("got %q, %v, want %s", got, err, want)
		}
	}
	if got, err := durationexact.Add("9007199254740993", "1", "9007199254740993"); err == nil || got != "" {
		t.Fatalf("over-limit sum returned %q, %v", got, err)
	}
}

func TestEndpointBoundaries(t *testing.T) {
	for _, tc := range []struct {
		start, end endpoint
		want       string
	}{
		{endpoint{}, endpoint{}, "0"},
		{endpoint{Seconds: -1, Nanoseconds: 999999999}, endpoint{}, "1"},
		{endpoint{Seconds: math.MinInt64}, endpoint{Seconds: math.MaxInt64}, "18446744073709551615000000000"},
	} {
		got, err := durationexact.Between(tc.start, tc.end, tc.want)
		if err != nil || got != tc.want {
			t.Fatalf("Between(%v, %v) = %q, %v, want %s", tc.start, tc.end, got, err, tc.want)
		}
	}
}

func TestInvalidIntervals(t *testing.T) {
	for _, pair := range [][2]endpoint{
		{{Seconds: 1}, {}},
		{{Nanoseconds: 1}, {}},
		{{Nanoseconds: -1}, {}},
		{{}, {Nanoseconds: 1000000000}},
		{{}, {Nanoseconds: 1 << 32}},
	} {
		if got, err := durationexact.Between(pair[0], pair[1], "10000000000"); err == nil || got != "" {
			t.Fatalf("Between(%v) returned %q, %v", pair, got, err)
		}
	}
}

func TestRejectNoncanonicalDecimal(t *testing.T) {
	for _, bad := range []string{"", "00", "01", "-0", "+1", "1.0", "1e2", "0x10", "1_0", " 1", "1\n", "１"} {
		for _, args := range [][3]string{{bad, "0", "10"}, {"0", bad, "10"}, {"0", "0", bad}} {
			if got, err := durationexact.Add(args[0], args[1], args[2]); err == nil || got != "" {
				t.Fatalf("Add(%q) returned %q, %v", args, got, err)
			}
		}
		if got, err := durationexact.Between(endpoint{}, endpoint{}, bad); err == nil || got != "" {
			t.Fatalf("Between with maximum %q returned %q, %v", bad, got, err)
		}
	}
}

package durationexact_test

import (
	"testing"

	"github.com/3rkes/ci-verification-layer/services/wastereport/durationexact"
)

func TestVerifySubtotal(t *testing.T) {
	type job = durationexact.MeasuredJob
	at := func(s, ns int64) durationexact.Endpoint {
		return durationexact.Endpoint{Seconds: s, Nanoseconds: ns}
	}

	// Both jobs cross second 1. They run for 300 ms and 400 ms,
	// while the span from earliest start to latest end is only 500 ms.
	a := job{Start: at(0, 800_000_000), End: at(1, 100_000_000)}
	b := job{Start: at(0, 900_000_000), End: at(1, 300_000_000)}
	overlap := []job{a, b}
	large := []job{{Start: at(0, 0), End: at(9_007_199, 254_740_993)}}
	zero := []job{{Start: at(1, 0), End: at(1, 0)}}

	for _, tc := range []struct {
		name    string
		jobs    []job
		maximum string
		claim   string
		want    string // Empty means an error with no count.
	}{
		{"overlap at limit", overlap, "700000000", "700000000", "700000000"},
		{"reordered", []job{b, a}, "800000000", "700000000", "700000000"},
		{"wall span", overlap, "700000000", "500000000", ""},
		{"aggregate exceeds limit", overlap, "699999999", "700000000", ""},
		{"above 2^53", large, "9007199254740993", "9007199254740993", "9007199254740993"},
		{"one ns short", large, "9007199254740993", "9007199254740992", ""},
		{"measured zero", zero, "0", "0", "0"},
		{"no measurements", nil, "0", "0", ""},
		{"leading zero", zero, "0", "00", ""},
		{"signed", zero, "0", "+0", ""},
		{"space", zero, "0", "0 ", ""},
		{"missing", zero, "0", "", ""},
		{"invalid maximum", zero, "00", "0", ""},
		{"reversed after valid job", []job{a, {Start: b.End, End: b.Start}}, "700000000", "300000000", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := durationexact.VerifySubtotal(tc.jobs, tc.maximum, tc.claim)
			if got != tc.want || (err != nil) != (tc.want == "") {
				t.Fatalf("got %q, %v; want %q, error=%t", got, err, tc.want, tc.want == "")
			}
		})
	}
}

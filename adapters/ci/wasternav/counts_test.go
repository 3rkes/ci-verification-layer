package wasternav

import (
	"math"
	"slices"
	"testing"
)

func TestSyntheticCounts(t *testing.T) {
	next := "sheet-two"
	for _, tc := range []struct {
		name                  string
		firstRows, secondRows int
		wantRequests          []string
		valid                 bool
	}{
		{"negative first page", -1, 1, []string{first}, false},
		{"negative second page", 1, -1, []string{first, second}, false},
		{"MaxInt plus one", math.MaxInt, 1, []string{first, second}, false},
		{"MaxInt plus zero", math.MaxInt, 0, []string{first, second}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &recorder{pages: map[string]page{
				first:  {rows: tc.firstRows, next: &next},
				second: {rows: tc.secondRows},
			}}
			got := collect(r)
			if !slices.Equal(r.requests, tc.wantRequests) {
				t.Fatalf("requests %v, want %v", r.requests, tc.wantRequests)
			}
			if !tc.valid {
				if got.state != "partial" || got.diagnostic != "invalid row count" || got.total != nil {
					t.Fatalf("expected partial with invalid row count and unknown total, got %+v", got)
				}
				return
			}
			if got.state != "exhausted" || got.diagnostic != "" || got.total == nil || *got.total != math.MaxInt {
				t.Fatalf("expected exhausted with known MaxInt total, got %+v", got)
			}
		})
	}
}

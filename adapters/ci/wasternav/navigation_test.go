package wasternav

import (
	"slices"
	"testing"
)

func TestSyntheticCollection(t *testing.T) {
	ref := func(s string) *string { return &s }
	for _, tc := range []struct {
		name              string
		pages             map[string]page
		wantRequests      []string
		state, diagnostic string
		total             int // Used only for exhausted cases.
	}{
		{"known zero", map[string]page{first: {}}, []string{first}, "exhausted", "", 0},
		{"relative", map[string]page{first: {2, ref("sheet-two")}, second: {3, nil}}, []string{first, second}, "exhausted", "", 5},
		{"ambiguous origin", map[string]page{first: {2, ref("unspecified-origin/fixture-repo/report/sheet-two")}}, []string{first}, "partial", "continuation rejected", 0},
		{"other repository", map[string]page{first: {2, ref("fixture-origin/other-repo/report/sheet-two")}}, []string{first}, "partial", "continuation rejected", 0},
		{"other route", map[string]page{first: {2, ref("fixture-origin/fixture-repo/other/sheet-two")}}, []string{first}, "partial", "continuation rejected", 0},
		{"empty reference", map[string]page{first: {0, ref("")}}, []string{first}, "partial", "continuation rejected", 0},
		{"repeat", map[string]page{first: {2, ref("sheet-two")}, second: {3, ref("sheet-two")}}, []string{first, second}, "partial", "continuation rejected", 0},
		{"missing page", map[string]page{first: {0, ref("sheet-two")}}, []string{first, second}, "partial", "fixture page unavailable", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &recorder{pages: tc.pages}
			got := collect(r)
			if !slices.Equal(r.requests, tc.wantRequests) {
				t.Fatalf("requests %v, want %v", r.requests, tc.wantRequests)
			}
			if got.state != tc.state || got.diagnostic != tc.diagnostic {
				t.Fatalf("unexpected status or diagnostic: %q %q", got.state, got.diagnostic)
			}
			if tc.state == "partial" && got.total != nil {
				t.Fatal("partial total must be unknown")
			}
			if tc.state == "exhausted" && (got.total == nil || *got.total != tc.total) {
				t.Fatalf("expected known total %d", tc.total)
			}
		})
	}
}

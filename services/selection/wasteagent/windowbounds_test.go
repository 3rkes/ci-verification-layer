package wasteagent_test

import (
	"encoding/json"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"

	wa "github.com/3rkes/ci-verification-layer/services/selection/wasteagent"
)

func windowPages() []wa.RosterPage {
	return []wa.RosterPage{
		{IDs: []string{"private-A", "private-B"}, Deliveries: []wa.Delivery{
			{ChangeID: "private-B", Provenance: "human"},
			{ChangeID: "private-other", Provenance: "agent"},
		}},
		{IDs: []string{"private-B", "private-C"}, Deliveries: []wa.Delivery{
			{ChangeID: "private-A", Provenance: "agent"},
		}},
	}
}

func TestBoundWindowShareOverlap(t *testing.T) {
	pages := windowPages()
	observed, err := wa.CountRosterPagesDetailed(pages)
	if err != nil || observed.Total != 3 || *observed.Lower != 1 || *observed.Upper != 2 ||
		observed.Unknowns.Absent != 1 || observed.Unmatched != 1 || observed.ExcessAppearances != 1 {
		t.Fatalf("unexpected fixture evidence %+v, %v", observed, err)
	}
	for _, n := range []int{5, 3, math.MaxInt} {
		total := n
		got, err := wa.BoundWindowShare(pages, &total)
		if err != nil || total != n || !reflect.DeepEqual(got.Observed, observed) {
			t.Fatalf("total %d changed evidence %+v, %v", n, got, err)
		}
		total = 0
		if *got.Total != n || *got.Missing != n-3 || *got.Lower != 1 || *got.Upper != n-1 {
			t.Fatalf("incorrect window bounds for %d", n)
		}
	}
}

func TestBoundWindowShareUnknownTotal(t *testing.T) {
	pages := windowPages()
	want, err := wa.CountRosterPagesDetailed(pages)
	if err != nil {
		t.Fatal(err)
	}
	got, err := wa.BoundWindowShare(pages, nil)
	if err != nil || !reflect.DeepEqual(got, wa.WindowShare{Observed: want}) {
		t.Fatalf("unexpected result %+v, %v", got, err)
	}
}

func TestBoundWindowShareEmpty(t *testing.T) {
	for _, n := range []int{0, 4} {
		got, err := wa.BoundWindowShare(nil, &n)
		if err != nil || *got.Total != n || *got.Missing != n || got.Observed != (wa.RosterPageDetails{}) {
			t.Fatalf("unexpected empty result %+v, %v", got, err)
		}
		if n == 0 {
			if got.Lower != nil || got.Upper != nil {
				t.Fatal("fraction with zero denominator")
			}
		} else if *got.Lower != 0 || *got.Upper != n {
			t.Fatal("incomplete range")
		}
	}
}

func TestBoundWindowShareAtomicErrors(t *testing.T) {
	bad := append(windowPages(), wa.RosterPage{IDs: []string{"private-D", "private-D"}})
	for _, tc := range []struct {
		pages []wa.RosterPage
		total int
	}{
		{nil, -1}, {windowPages(), 2}, {bad, 5},
	} {
		got, err := wa.BoundWindowShare(tc.pages, &tc.total)
		if err == nil || got != (wa.WindowShare{}) || strings.Contains(err.Error(), "private-") {
			t.Fatalf("expected anonymous error and zero result, got %+v, %v", got, err)
		}
	}
}

func TestBoundWindowSharePermutationAndPrivacy(t *testing.T) {
	n := 5
	pages := windowPages()
	want, err := wa.BoundWindowShare(pages, &n)
	if err != nil || !reflect.DeepEqual(pages, windowPages()) {
		t.Fatal("input changed or rejected", err)
	}
	slices.Reverse(pages[0].IDs)
	slices.Reverse(pages[0].Deliveries)
	slices.Reverse(pages)
	before, err := json.Marshal(pages)
	if err != nil {
		t.Fatal(err)
	}
	got, err := wa.BoundWindowShare(pages, &n)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatal("permutation changed result", err)
	}
	after, err := json.Marshal(pages)
	if err != nil || !slices.Equal(before, after) {
		t.Fatal("mutated input", err)
	}
	data, err := json.Marshal(got)
	if err != nil || strings.Contains(string(data), "private-") {
		t.Fatal("expected anonymous output", err)
	}
}

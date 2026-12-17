package wasteoverlap_test

import (
	"reflect"
	"testing"

	wo "github.com/3rkes/ci-verification-layer/services/selection/wasteoverlap"
)

type span1282 struct {
	start, end int64
	label      string
}

func TestFlakyUncertaintyOracle1282(t *testing.T) {
	for _, tc := range []struct {
		name  string
		spans []span1282
	}{
		{"empty", nil},
		{"observed_zero", []span1282{{2, 2, "unknown"}}},
		{"known_overlap_and_gap", []span1282{{0, 4, "flaky"}, {2, 5, "non_flaky"}, {6, 7, "flaky"}}},
		{"unknown_is_not_verified", []span1282{{1, 6, "unknown"}}},
		{"fully_masked", []span1282{{0, 7, "non_flaky"}, {1, 6, "unknown"}, {2, 5, "flaky"}}},
		{"touching_unknowns", []span1282{{1, 3, "unknown"}, {3, 6, "unknown"}, {2, 4, "flaky"}}},
		{"three_concurrent_unknowns", []span1282{{3, 9, "unknown"}, {0, 6, "flaky"}, {2, 7, "unknown"}, {4, 8, "unknown"}, {5, 7, "non_flaky"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var rows []wo.Interval
			var labels []string
			for _, s := range tc.spans {
				rows = append(rows, wo.Interval{StartMS: &s.start, EndMS: &s.end})
				labels = append(labels, s.label)
			}
			want := oracle1282(tc.spans)
			bounds, err := wo.SummarizeFlakyCoactivityBounds(rows, labels)
			if err != nil || !reflect.DeepEqual(bounds, want.FlakyCoactivityBounds) {
				t.Errorf("bounds = %+v, %v; want %+v", bounds, err, want.FlakyCoactivityBounds)
			}
			got, err := wo.SummarizeFlakyUncertainty(rows, labels)
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("uncertainty = %+v, %v; want %+v", got, err, want)
			}
			if got.UnknownWithFlakyMS+got.UnknownOnlyMS != got.FlakyOnlyUpperMS-got.FlakyOnlyLowerMS {
				t.Error("uncertainty buckets do not partition the bounds gap")
			}
		})
	}
}

// Scan small synthetic clocks one millisecond at a time. Bucket membership
// uses only the original evidence, independent of hypothetical assignments.
func oracle1282(spans []span1282) wo.FlakyUncertainty {
	var want wo.FlakyUncertainty
	var occupied, end int64
	var unknown []int
	for i, s := range spans {
		end = max(end, s.end)
		if s.label == "unknown" {
			unknown = append(unknown, i)
		}
	}
	if len(spans) > 0 {
		want.OccupiedMS = &occupied
	}
	for tick := int64(0); tick < end; tick++ {
		active := map[string]bool{}
		for _, s := range spans {
			if s.start <= tick && tick < s.end {
				active[s.label] = true
			}
		}
		if len(active) > 0 {
			occupied++
		}
		if active["unknown"] && !active["non_flaky"] {
			if active["flaky"] {
				want.UnknownWithFlakyMS++
			} else {
				want.UnknownOnlyMS++
			}
		}
	}

	// Each bit resolves one entire interval before any ticks are counted.
	for mask := 0; mask < 1<<len(unknown); mask++ {
		resolved := append([]span1282(nil), spans...)
		for bit, i := range unknown {
			resolved[i].label = "non_flaky"
			if mask&(1<<bit) != 0 {
				resolved[i].label = "flaky"
			}
		}
		var total int64
		for tick := int64(0); tick < end; tick++ {
			var flaky, other bool
			for _, s := range resolved {
				if tick < s.start || tick >= s.end {
					continue
				}
				if s.label == "flaky" {
					flaky = true
				} else {
					other = true
				}
			}
			if flaky && !other {
				total++
			}
		}
		if mask == 0 || total < want.FlakyOnlyLowerMS {
			want.FlakyOnlyLowerMS = total
		}
		want.FlakyOnlyUpperMS = max(want.FlakyOnlyUpperMS, total)
	}
	return want
}

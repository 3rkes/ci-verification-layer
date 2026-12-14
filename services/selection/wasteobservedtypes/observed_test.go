package wasteobservedtypes

import (
	"reflect"
	"testing"
	"time"
)

type testKey struct {
	suite string
	name  string
}

type observedReceipt struct {
	key     testKey
	elapsed time.Duration
}

type independentEstimate struct {
	key       testKey
	predicted time.Duration
}

type evidence struct {
	observed  map[testKey]time.Duration
	estimated map[testKey]time.Duration
}

func bind(receipts []observedReceipt, estimates []independentEstimate) evidence {
	result := evidence{map[testKey]time.Duration{}, map[testKey]time.Duration{}}
	for _, receipt := range receipts {
		result.observed[receipt.key] += receipt.elapsed
	}
	for _, estimate := range estimates {
		result.estimated[estimate.key] = estimate.predicted
	}
	return result
}

func TestObservedAndEstimatedTime(t *testing.T) {
	target := testKey{"fictional-suite", "TestAmber"}
	other := testKey{"fictional-suite", "TestCobalt"}
	amber := observedReceipt{target, 7 * time.Second}
	cobalt := observedReceipt{other, 11 * time.Second}
	estimate := independentEstimate{target, 7 * time.Second}

	for _, tc := range []struct {
		name     string
		receipts []observedReceipt
		want     map[testKey]time.Duration
	}{
		{"both_sources", []observedReceipt{amber, cobalt}, map[testKey]time.Duration{target: 7 * time.Second, other: 11 * time.Second}},
		{"estimate_substitution", []observedReceipt{cobalt}, map[testKey]time.Duration{other: 11 * time.Second}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := bind(tc.receipts, []independentEstimate{estimate})
			if !reflect.DeepEqual(got.observed, tc.want) {
				t.Errorf("observed times = %v, want %v", got.observed, tc.want)
			}
			wantEstimate := map[testKey]time.Duration{target: 7 * time.Second}
			if !reflect.DeepEqual(got.estimated, wantEstimate) {
				t.Errorf("estimated times = %v, want %v", got.estimated, wantEstimate)
			}
		})
	}
}

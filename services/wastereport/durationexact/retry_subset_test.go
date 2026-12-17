package durationexact

import "testing"

func TestMeasuredRetrySubset(t *testing.T) {
	const (
		total = "63000000000"
		short = "2000000000"
		long  = "61000000000"
	)
	first := MeasuredJob{End: Endpoint{Seconds: 61}}
	second := MeasuredJob{Start: Endpoint{Seconds: 61}, End: Endpoint{Seconds: 63}}
	original := classifiedMeasurement{first, classOriginal}
	retry := classifiedMeasurement{second, classRetry}
	unknown := classifiedMeasurement{second, classUnknown}
	invalid := classifiedMeasurement{MeasuredJob{End: Endpoint{Nanoseconds: -1}}, classRetry}
	mixed := []classifiedMeasurement{original, retry}
	swapped := []classifiedMeasurement{{first, classRetry}, {second, classOriginal}}

	for _, tc := range []struct {
		name          string
		rows          []classifiedMeasurement
		maximum       string
		observedClaim string
		retryClaim    string
		wantObserved  string
		wantRetry     string
	}{
		{"mixed", mixed, total, total, short, total, short},
		{"reordered", []classifiedMeasurement{retry, original}, total, total, short, total, short},
		{"stale after swap", swapped, total, total, short, total, ""},
		{"updated after swap", swapped, total, total, long, total, long},
		{"one ns off", mixed, total, total, "2000000001", total, ""},
		{"wrong observed", mixed, total, "62999999999", short, "", ""},
		{"unknown zero", []classifiedMeasurement{original, unknown}, total, total, "0", total, ""},
		{"unknown nonzero", []classifiedMeasurement{unknown, original}, total, total, short, total, ""},
		{"all original", []classifiedMeasurement{original, {second, classOriginal}}, total, total, "0", total, "0"},
		{"both retries", []classifiedMeasurement{{first, classRetry}, retry}, total, total, total, total, total},
		{"invalid endpoint", []classifiedMeasurement{original, invalid}, total, long, "0", "", ""},
		{"subtotal overflow", mixed, "62999999999", total, short, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			observed, retry, err := verifyMeasuredRetrySubset(tc.rows, tc.maximum, tc.observedClaim, tc.retryClaim)
			wantErr := tc.wantRetry == ""
			if observed != tc.wantObserved || retry != tc.wantRetry || (err != nil) != wantErr {
				t.Fatalf("got (%q, %q, %v), want (%q, %q), error expected %t", observed, retry, err, tc.wantObserved, tc.wantRetry, wantErr)
			}
		})
	}
}

package rationalminutes

import "testing"

func TestObservedBucketConservation(t *testing.T) {
	for _, tc := range []struct {
		name, assigned, fixed, unassigned, observed string
		wantNS                                     string
	}{
		{"exact", "1", "1/60", "1/30", "21/20", "63000000000"},
		{"zero", "0", "0", "0", "0", "0"},
		{"beyond int64", "100000000", "100000000", "0", "200000000", "12000000000000000000"},
		{"one microsecond over", "1", "1/60", "1/30", "63000001/60000000", ""},
		{"missing fixed", "1", "", "0", "1", ""},
		{"two half microseconds", "1/120000000", "0", "1/120000000", "1/60000000", ""},
		{"noncanonical observed", "1", "0", "0", "2/2", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := verifiedObservedNanoseconds(tc.assigned, tc.fixed, tc.unassigned, tc.observed)
			if tc.wantNS == "" {
				if err == nil || got != nil {
					t.Fatalf("got (%v, %v), want nil and an error", got, err)
				}
				return
			}
			if err != nil || got == nil || got.String() != tc.wantNS {
				t.Fatalf("got (%v, %v), want (%s, nil)", got, err, tc.wantNS)
			}
		})
	}
}

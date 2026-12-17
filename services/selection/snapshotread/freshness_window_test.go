package snapshotread

import (
	"context"
	"reflect"
	"testing"
	"time"
)

func TestSnapshotFreshnessWindow(t *testing.T) {
	now := time.Date(2026, time.January, 2, 12, 0, 0, 123, time.UTC)
	earliest := now.Add(-time.Hour)
	offset := time.FixedZone("UTC+05:30", 5*3600+30*60)
	ctx := fixedDeadline{context.Background(), now.Add(2 * time.Second)}
	clock := func() time.Time { return now }

	for _, tc := range []struct {
		name     string
		lower    time.Time
		measured time.Time
		want     Reason
	}{
		{"at earliest", earliest, earliest, ""},
		{"at now", earliest, now, ""},
		{"earliest in another offset", earliest, earliest.In(offset), ""},
		{"now in another offset", earliest, now.In(offset), ""},
		{"inside window", earliest, now.Add(-time.Minute), ""},
		{"one nanosecond early", earliest, earliest.Add(-time.Nanosecond), Stale},
		{"one nanosecond ahead", earliest, now.Add(time.Nanosecond), Invalid},
		{"zero measurement", earliest, time.Time{}, Invalid},
		{"zero earliest", time.Time{}, now, Invalid},
		{"future earliest", now.Add(time.Nanosecond), now, Invalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, f := fixtures()
			w.Earliest, f.MeasuredAt = tc.lower, tc.measured
			got := read(ctx, w, ready(f), clock)
			if tc.want != "" {
				if got.Reason != tc.want || got.Evidence != nil || !got.FullSuite() {
					t.Fatalf("got %+v, want %s with nil evidence and full suite", got, tc.want)
				}
				return
			}

			// A fresh fixture keeps the expected slices independent of the input.
			// DeepEqual distinguishes measured-empty coverage from nil.
			_, expected := fixtures()
			if got.Reason != "" || got.FullSuite() || !reflect.DeepEqual(got.Evidence, &expected.Evidence) {
				t.Fatalf("got reason %q, evidence %+v, want success with %+v", got.Reason, got.Evidence, expected.Evidence)
			}
		})
	}
}

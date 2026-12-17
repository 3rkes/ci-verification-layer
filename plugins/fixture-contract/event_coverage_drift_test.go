package contract

import (
	"reflect"
	"slices"
	"testing"
)

func TestResultRedeliveryCoverageDrift(t *testing.T) {
	// Enrich each result separately so only reconcile sees redeliveries.
	enriched := func(paths []string) []event {
		deliveries := siblingMeasurements()
		if paths != nil {
			deliveries = append(deliveries, measurement(b, 2, slices.Clone(paths)))
		}
		return joinCoverage(coverageTrace{rows(), 1}, deliveries).events
	}

	retry := []string{"src/retry.py", "src/shared.py"}
	changed := []string{"src/retry.py", "src/selected.py"}
	empty := []string{}
	for _, tc := range []struct {
		name          string
		first, second []string
		complete      bool
	}{
		{"changed paths", retry, changed, false},
		{"changed paths reversed", changed, retry, false},
		{"omitted then empty", nil, empty, false},
		{"empty then omitted", empty, nil, false},
		{"identical paths", retry, retry, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := rows()[2]
			if tc.first != nil {
				paths := slices.Clone(tc.first)
				want.Coverage = &paths
			}
			for _, order := range []string{"AB", "ABA"} {
				t.Run(order, func(t *testing.T) {
					events := append(enriched(tc.first), enriched(tc.second)[2])
					if order == "ABA" {
						events = append(events, enriched(tc.first)[2])
					}
					got := reconcile(trust(t), job(), collected(), events)
					k := key{b, 2}
					check(t, got, tc.complete, k)
					if confirmed := got.confirmed[k]; !reflect.DeepEqual(confirmed, want) {
						t.Fatalf("confirmed B2 = %+v, want first delivery %+v", confirmed, want)
					}
				})
			}
		})
	}
}

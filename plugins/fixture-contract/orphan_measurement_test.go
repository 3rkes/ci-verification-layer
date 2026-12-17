package contract

import (
	"reflect"
	"testing"
)

func TestCoverageCannotSupplyMissingResult(t *testing.T) {
	ledger := trust(t)
	retry := measurement(b, 2, []string{"src/retry.py", "src/shared.py"})
	deliveries := append(siblingMeasurements(), retry)

	covered := rows()
	covered[0].Coverage = &[]string{"src/selected.py"}
	covered[1].Coverage = &[]string{}
	covered[2].Coverage = &[]string{"src/retry.py", "src/shared.py"}

	for _, tc := range []struct {
		name         string
		native, want []event
		complete     bool
		misses       []key
	}{
		{"missing B2", rows()[:2], covered[:2], false, nil},
		{"missing A1", rows()[1:], covered[1:], false, []key{{b, 2}}},
		{"all results", rows(), covered, true, []key{{b, 2}}},
		{"no results", []event{}, []event{}, false, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := joinCoverage(coverageTrace{tc.native, 1}, deliveries)
			if got.exit != 1 || !reflect.DeepEqual(got.events, tc.want) {
				t.Fatalf("got exit %d and events %+v, want exit 1 and events %+v", got.exit, got.events, tc.want)
			}
			check(t, reconcile(ledger, job(), collected(), got.events), tc.complete, tc.misses...)
		})
	}
}

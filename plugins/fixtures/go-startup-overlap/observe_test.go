package overlap

import (
	"reflect"
	"testing"
)

func TestStartupOverlap(t *testing.T) {
	for _, tc := range []struct {
		name       string
		start, end snapshot
		want       map[blockID]evidence
	}{
		{"mixed", snapshot{1: true, 2: false}, snapshot{1: true, 2: true}, map[blockID]evidence{1: ambiguous, 2: attributed}},
		{"zero baseline", snapshot{1: false, 2: false}, snapshot{1: true, 2: false}, map[blockID]evidence{1: attributed}},
		{"identical hits", snapshot{1: true}, snapshot{1: true}, map[blockID]evidence{1: ambiguous}},
		{"swapped inventory", snapshot{1: false, 2: false}, snapshot{1: true, 3: true}, nil},
		{"extra block", snapshot{1: false}, snapshot{1: true, 2: true}, nil},
		{"lost startup hit", snapshot{1: true, 2: false}, snapshot{1: false, 2: true}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, exit := range []int{0, 17} {
				var failures []testID
				if exit != 0 {
					failures = []testID{5, 8, 5}
				}
				got := observe(tc.start, tc.end, exit, failures)
				if got.exit != exit || !reflect.DeepEqual(got.failures, failures) || !reflect.DeepEqual(got.blocks, tc.want) || got.misses != nil || !got.fullSuite {
					t.Errorf("exit %d: got %+v, want blocks %v, failures %v, unknown misses and full suite", exit, got, tc.want, failures)
				}
			}
		})
	}
}

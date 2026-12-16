// From services/selection:
// go test -count=1 -v ./wasteprovenancedissent -run '^TestProvenanceDissent$'
package wasteprovenancedissent_test

import (
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/wasteagent"
)

func TestProvenanceDissent(t *testing.T) {
	for _, tc := range []struct {
		majority, opposite, want string
	}{
		{"human", "agent", "human"},
		{"agent", "human", "agent"},
	} {
		t.Run(tc.majority, func(t *testing.T) {
			unanimous := make([]string, 32)
			for i := range unanimous {
				unanimous[i] = tc.majority
			}
			if got := wasteagent.Classify(unanimous); got != tc.want {
				t.Errorf("unanimous records: got %q, want %q", got, tc.want)
			}

			for _, dissent := range []string{tc.opposite, "", "unrecognized"} {
				for pos := range unanimous {
					records := append([]string(nil), unanimous...)
					records[pos] = dissent
					if got := wasteagent.Classify(records); got != "unknown" {
						t.Errorf("31 matching, records[%d] = %q: got %q, want unknown", pos, dissent, got)
					}

					records = append(records, unanimous[:31]...)
					if got := wasteagent.Classify(records); got != "unknown" {
						t.Errorf("62 matching, records[%d] = %q: got %q, want unknown", pos, dissent, got)
					}
				}
			}
		})
	}
}

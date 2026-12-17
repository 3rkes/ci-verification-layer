package contract

import (
	"encoding/json"
	"testing"
)

func TestRepeatedGoCoverageByExecution(t *testing.T) {
	v, j := repeatedGoFixture(t)
	events, exit, ok := repeatedGoTrace(t, repeatedGoJSON)
	if !ok || exit != 1 || len(events) != 2 {
		t.Fatalf("invalid repeated Go trace: valid=%t exit=%d events=%v", ok, exit, events)
	}

	goPaths := func(n int, paths ...string) coverageDelivery {
		d := measurement(b, n, paths)
		d.runner = "go"
		return d
	}
	for _, tc := range []struct {
		name       string
		deliveries []coverageDelivery
		want       [2]string
	}{
		{
			name:       "reverse delivery",
			deliveries: []coverageDelivery{goPaths(2, "retry.go"), goPaths(1, "first.go")},
			want:       [2]string{`["first.go"]`, `["retry.go"]`},
		},
		{
			name:       "unmeasured failure and measured empty pass",
			deliveries: []coverageDelivery{goPaths(2, []string{}...)},
			want:       [2]string{"", "[]"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := joinCoverage(coverageTrace{events, exit}, tc.deliveries)
			if got.exit != 1 || len(got.events) != 2 ||
				got.events[0].outcome != (outcome{key{b, 1}, "failed"}) ||
				got.events[1].outcome != (outcome{key{b, 2}, "passed"}) {
				t.Fatalf("want failure then pass and package exit 1, got %+v", got)
			}
			for i, e := range got.events {
				data, err := json.Marshal(e)
				if err != nil {
					t.Fatal(err)
				}
				var wire struct{ Coverage json.RawMessage }
				if err := json.Unmarshal(data, &wire); err != nil {
					t.Fatal(err)
				}
				if string(wire.Coverage) != tc.want[i] {
					t.Errorf("B%d coverage = %q, want %q", i+1, wire.Coverage, tc.want[i])
				}
			}
			check(t, reconcile(v, j, map[string]string{b: "skipped"}, got.events), true, key{b, 1})
		})
	}
}

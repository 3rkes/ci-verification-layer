package outcomeexport_test

import (
	"encoding/json"
	"math"
	"testing"
	"time"

	"github.com/3rkes/ci-verification-layer/services/selection/outcome"
	"github.com/3rkes/ci-verification-layer/services/selection/outcomeexport"
)

func TestProjection(t *testing.T) {
	for _, tc := range []struct {
		name string
		rows []outcome.Attempt
		want string
	}{
		{"empty", nil, `{"full_suite":0,"invalid":0,"timeout":0,"unknown":0}`},
		{"mixed", []outcome.Attempt{
			{Result: outcome.Selected}, {Result: outcome.FullSuite},
			{Result: outcome.InvalidResult}, {Result: outcome.TimedOut, Elapsed: -1},
			{Result: outcome.FullSuite, Elapsed: 3 * time.Second},
			{Result: outcome.TimedOut}, {}, {Result: "synthetic/repo/path/test/run"},
		}, `{"full_suite":1,"invalid":2,"timeout":2,"unknown":2}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			snapshot := outcome.Count(tc.rows)
			for i := 0; i < 2; i++ {
				got, err := outcomeexport.Project(snapshot)
				if err != nil {
					t.Fatal(err)
				}
				data, err := json.Marshal(got)
				if err != nil || string(data) != tc.want {
					t.Fatalf("read %d: got %s, %v; want %s", i, data, err, tc.want)
				}
			}
		})
	}
}

func TestInvalidSnapshot(t *testing.T) {
	for _, c := range []outcome.Counts{
		{Received: -1}, {Terminal: -1}, {FullSuite: -1}, {Invalid: -1},
		{Timeout: -1}, {Unknown: -1}, {Received: 1}, {FullSuite: 1},
		{Received: math.MaxInt, Terminal: math.MaxInt, Invalid: 1},
	} {
		if got, err := outcomeexport.Project(c); err == nil || got != (outcomeexport.Counts{}) {
			t.Errorf("Project(%+v) = %+v, %v", c, got, err)
		}
	}
}

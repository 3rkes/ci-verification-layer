package outcome

import (
	"reflect"
	"testing"
	"time"
)

func TestCount(t *testing.T) {
	last := 3*time.Second - time.Nanosecond
	for _, tc := range []struct {
		name  string
		input []Attempt
		want  Counts
	}{
		{"empty", nil, Counts{}},
		{"decisions and fallback", []Attempt{{FullSuite, last}, {Selected, 0}}, Counts{Received: 2, Terminal: 2, FullSuite: 1, DecisionLatency: []time.Duration{last, 0}}},
		{"unfinished and unknown", []Attempt{{}, {UnknownResult, time.Second}, {"unexpected", time.Second}}, Counts{Received: 3, Unknown: 3}},
		{"invalid response and reversed timelines", []Attempt{{InvalidResult, time.Second}, {Selected, -1}, {TimedOut, -1}}, Counts{Received: 3, Invalid: 3}},
		{"deadline", []Attempt{{Selected, 3 * time.Second}, {"", 4 * time.Second}, {TimedOut, time.Second}}, Counts{Received: 3, Timeout: 3}},
		{"mixed", []Attempt{{Selected, 0}, {}, {InvalidResult, 0}, {FullSuite, 3 * time.Second}}, Counts{Received: 4, Terminal: 1, Invalid: 1, Unknown: 1, Timeout: 1, DecisionLatency: []time.Duration{0}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Count(tc.input)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("Count = %+v, want %+v", got, tc.want)
			}
			if got.Received != got.Terminal+got.Invalid+got.Unknown+got.Timeout || got.Received != len(tc.input) {
				t.Fatalf("attempts lost or counted twice: %+v", got)
			}
		})
	}
}

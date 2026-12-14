package wasteclockidentity

import "testing"

type clock struct {
	source, grain string
}

type receipt struct {
	clock
	ms int
}

// Each request has its own label. Match its source and grain together.
func bind(requests map[string]clock, receipts []receipt) map[string]int {
	values := make(map[string]int)
	for label, want := range requests {
		for _, got := range receipts {
			if got.clock == want {
				values[label] = got.ms
			}
		}
	}
	return values
}

func TestClockSourceIdentity(t *testing.T) {
	requests := map[string]clock{
		"elapsed-test": {"test-reporter", "test-case"},
		"runner-time":  {"runner-clock", "job"},
	}
	elapsed := receipt{clock{"test-reporter", "test-case"}, 17}
	runner := receipt{clock{"runner-clock", "job"}, 17}
	for _, tc := range []struct {
		name  string
		input []receipt
		want  map[string]int
	}{
		{"equal_durations", []receipt{elapsed, runner}, map[string]int{"elapsed-test": 17, "runner-time": 17}},
		{"runner_replaces_elapsed", []receipt{runner, runner}, map[string]int{"runner-time": 17}},
		{"elapsed_only", []receipt{elapsed}, map[string]int{"elapsed-test": 17}},
		{"crossed_grains", []receipt{{clock{"test-reporter", "job"}, 17}, {clock{"runner-clock", "test-case"}, 17}}, map[string]int{}},
		{"different_values", []receipt{{runner.clock, 29}, {elapsed.clock, 0}}, map[string]int{"elapsed-test": 0, "runner-time": 29}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := bind(requests, tc.input)
			if len(got) != len(tc.want) {
				t.Fatalf("labels: got %v, want %v", got, tc.want)
			}
			for label, want := range tc.want {
				value, present := got[label]
				if !present {
					t.Fatalf("missing label %q in %v", label, got)
				}
				if value != want {
					t.Errorf("%s: got %d ms, want %d ms", label, value, want)
				}
			}
		})
	}
}

package wasteexecutoracle

import (
	"reflect"
	"testing"
)

type executionKey struct {
	cell, name string
}

type receipt struct {
	key      executionKey
	executed bool
	seconds  int
}

type observation struct {
	known   bool
	seconds int
}

func reconcile(roster []executionKey, deliveries []receipt) map[executionKey]observation {
	result := make(map[executionKey]observation, len(roster))
	for _, key := range roster {
		result[key] = observation{}
	}
	for _, delivery := range deliveries {
		if _, expected := result[delivery.key]; expected && delivery.executed {
			result[delivery.key] = observation{true, delivery.seconds}
		}
	}
	return result
}

func TestIndependentExecutionInventory(t *testing.T) {
	roster := []executionKey{{"amber", "parse"}, {"blue", "parse"}, {"blue", "empty"}}
	amber := receipt{executionKey{"amber", "parse"}, true, 7}
	blue := receipt{executionKey{"blue", "parse"}, true, 7}
	zero := receipt{executionKey{"blue", "empty"}, true, 0}

	complete := map[executionKey]observation{
		{"amber", "parse"}: {true, 7},
		{"blue", "parse"}:  {true, 7},
		{"blue", "empty"}:  {true, 0},
	}
	missing := map[executionKey]observation{
		{"amber", "parse"}: {true, 7},
		{"blue", "parse"}:  {},
		{"blue", "empty"}:  {true, 0},
	}
	for _, tc := range []struct {
		name       string
		deliveries []receipt
		want       map[executionKey]observation
		rawSeconds int
	}{
		{"complete", []receipt{amber, blue, zero}, complete, 14},
		{"missing", []receipt{amber, zero}, missing, 7},
		{"cached_substitution", []receipt{amber, {executionKey{"blue", "parse"}, false, 7}, zero}, missing, 14},
		{"unrelated_substitution", []receipt{amber, {executionKey{"green", "parse"}, true, 7}, zero}, missing, 14},
		{"reordered_identical_replay", []receipt{zero, blue, amber, blue}, complete, 21},
	} {
		t.Run(tc.name, func(t *testing.T) {
			total := 0
			for _, delivery := range tc.deliveries {
				total += delivery.seconds
			}
			if total != tc.rawSeconds {
				t.Fatalf("raw delivery seconds = %d, want %d", total, tc.rawSeconds)
			}
			if got := reconcile(roster, tc.deliveries); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("per-execution observations = %#v, want %#v", got, tc.want)
			}
		})
	}
}

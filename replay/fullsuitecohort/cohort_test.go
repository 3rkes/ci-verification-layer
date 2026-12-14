package fullsuitecohort

import (
	"reflect"
	"sort"
	"testing"
)

const profile = "synthetic-linux-2cpu"

type job struct {
	id, profile string
	seconds     int
}

type attempt struct {
	id   string // run ID and attempt number
	jobs []job
}

// Each pinned full suite requires exactly the unit and integration jobs.
func total(a attempt) (int, string) {
	seen := map[string]int{}
	for _, j := range a.jobs {
		if j.profile != profile {
			return 0, "incompatible profile"
		}
		if j.id != "unit" && j.id != "integration" || j.seconds < 0 {
			return 0, "invalid job"
		}
		if previous, ok := seen[j.id]; ok && previous != j.seconds {
			return 0, "conflicting duplicate"
		}
		seen[j.id] = j.seconds
	}
	if len(seen) != 2 {
		return 0, "incomplete"
	}
	return seen["unit"] + seen["integration"], ""
}

type observation struct {
	id      string
	seconds *int
	reason  string
}

func reference(cohort []attempt) ([]observation, *float64) {
	var inputs []observation
	var totals []int
	for _, a := range cohort {
		seconds, reason := total(a)
		row := observation{id: a.id, reason: reason}
		if reason == "" {
			row.seconds = &seconds
			totals = append(totals, seconds)
		}
		inputs = append(inputs, row)
	}
	if len(totals) == 0 {
		return inputs, nil
	}
	sort.Ints(totals)
	n := len(totals)
	median := (float64(totals[(n-1)/2]) + float64(totals[n/2])) / 2
	return inputs, &median
}

var (
	a          = attempt{"a/1", []job{{"unit", profile, 30}, {"integration", profile, 50}, {"unit", profile, 30}}}
	retry      = attempt{"a/2", []job{{"unit", profile, 40}, {"integration", profile, 60}}}
	b          = attempt{"b/1", []job{{"unit", profile, 50}, {"integration", profile, 90}}}
	c          = attempt{"c/1", []job{{"unit", profile, 70}, {"integration", profile, 110}}}
	incomplete = attempt{"d/1", []job{{"unit", profile, 10}}}
	conflict   = attempt{"e/1", []job{{"unit", profile, 20}, {"integration", profile, 30}, {"unit", profile, 21}}}
	mismatch   = attempt{"f/1", []job{{"unit", profile, 20}, {"integration", "synthetic-4cpu", 30}}}
)

func included(id string, seconds int) observation {
	return observation{id: id, seconds: &seconds}
}

func TestReference(t *testing.T) {
	odd, even := 100.0, 120.0
	exclusions := []observation{
		{id: "d/1", reason: "incomplete"},
		{id: "e/1", reason: "conflicting duplicate"},
		{id: "f/1", reason: "incompatible profile"},
	}
	for _, tc := range []struct {
		name   string
		cohort []attempt
		want   []observation
		median *float64
	}{
		{"OddRetryAndRedelivery", []attempt{b, a, retry}, []observation{included("b/1", 140), included("a/1", 80), included("a/2", 100)}, &odd},
		{"EvenWithExclusions", []attempt{c, b, a, retry, incomplete, conflict, mismatch}, append([]observation{included("c/1", 180), included("b/1", 140), included("a/1", 80), included("a/2", 100)}, exclusions...), &even},
		{"AllExcludedUnknown", []attempt{incomplete, conflict, mismatch}, exclusions, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows, median := reference(tc.cohort)
			if !reflect.DeepEqual(rows, tc.want) {
				t.Errorf("input accounting differs: got %+v, want %+v", rows, tc.want)
			}
			if !reflect.DeepEqual(median, tc.median) {
				if median == nil {
					t.Fatal("unexpected unknown median")
				}
				t.Errorf("unexpected median %g", *median)
			}
		})
	}
}

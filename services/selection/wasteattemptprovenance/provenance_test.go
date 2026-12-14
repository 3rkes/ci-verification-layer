package wasteattemptprovenance

import (
	"reflect"
	"testing"
)

type attemptID struct {
	run    string
	number int
}

type observation struct {
	id                                 attemptID
	change, testedRevision, branchHead string
	seconds                            int
}

type changeRevision struct {
	change, revision string
}

const original = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
const superseding = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"

var observations = []observation{
	{attemptID{"workflow-A", 1}, "A", original, original, 11},
	{attemptID{"workflow-A", 2}, "A", original, superseding, 17},
	{attemptID{"workflow-B", 1}, "B", superseding, superseding, 23},
	{attemptID{"workflow-C", 1}, "C", "", superseding, 29},
}

func summarize(rows []observation) (map[attemptID]int, map[string]string) {
	evidence := map[changeRevision]string{
		{"A", original}:    "agent",
		{"B", superseding}: "human",
		{"C", superseding}: "human", // Would be a false attribution if the head were substituted.
	}
	timing := make(map[attemptID]int)
	classes := make(map[string]string)
	for _, row := range rows {
		timing[row.id] = row.seconds
		class, ok := evidence[changeRevision{row.change, row.testedRevision}]
		if !ok {
			class = "unknown"
		}
		classes[row.change] = class
	}
	return timing, classes
}

func TestDistinctAttemptTiming(t *testing.T) {
	got, _ := summarize(observations)
	want := map[attemptID]int{{"workflow-A", 1}: 11, {"workflow-A", 2}: 17, {"workflow-B", 1}: 23, {"workflow-C", 1}: 29}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("attempt seconds = %v, want %v", got, want)
	}
}

func TestTestedRevisionAcrossReruns(t *testing.T) {
	for _, n := range []int{1, 2} {
		_, got := summarize(observations[:n])
		if !reflect.DeepEqual(got, map[string]string{"A": "agent"}) {
			t.Fatalf("after %d attempts, change units = %v, want A=agent", n, got)
		}
	}
	_, got := summarize(observations)
	want := map[string]string{"A": "agent", "B": "human", "C": "unknown"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("change units = %v, want %v", got, want)
	}
}

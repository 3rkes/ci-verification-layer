package outcomeexport_test

import (
	"encoding/json"
	"reflect"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/3rkes/ci-verification-layer/services/selection/outcome"
	"github.com/3rkes/ci-verification-layer/services/selection/outcomeexport"
)

func TestConcurrentSnapshotReads(t *testing.T) {
	snapshot := outcome.Count([]outcome.Attempt{
		{Result: outcome.Selected, Elapsed: 29 * time.Millisecond},
		{Result: outcome.FullSuite, Elapsed: 7 * time.Millisecond},
		{Result: outcome.InvalidResult}, {Result: outcome.InvalidResult},
		{Result: outcome.TimedOut}, {}, {Result: "synthetic/repo/path/test/run"},
	})
	before := snapshot
	before.DecisionLatency = slices.Clone(snapshot.DecisionLatency)

	const readers = 32
	const want = `{"full_suite":1,"invalid":2,"timeout":1,"unknown":2}`
	var ready, done sync.WaitGroup
	ready.Add(readers)
	done.Add(readers)
	start := make(chan struct{})
	for range readers {
		go func() {
			defer done.Done()
			ready.Done()
			<-start
			counts, err := outcomeexport.Project(snapshot)
			if err != nil {
				t.Error(err)
				return
			}
			data, err := json.Marshal(counts)
			if err != nil || string(data) != want {
				t.Errorf("concurrent read = %s, %v; want %s", data, err, want)
			}
		}()
	}
	ready.Wait()
	close(start)
	done.Wait()
	if !reflect.DeepEqual(snapshot, before) {
		t.Errorf("source changed from %+v to %+v", before, snapshot)
	}
}

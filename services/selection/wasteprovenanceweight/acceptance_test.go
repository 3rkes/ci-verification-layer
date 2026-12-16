// From services/selection:
// go test -count=1 -v ./wasteprovenanceweight -run '^TestProvenanceWeight$'
package wasteprovenanceweight_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/3rkes/ci-verification-layer/services/selection/wasteagent"
	"github.com/3rkes/ci-verification-layer/services/selection/wasteflake"
)

func TestProvenanceWeight(t *testing.T) {
	type totals struct {
		changes int
		flakyMS int64
	}
	want := map[string]totals{
		"agent":   {1, 10},
		"human":   {1, 40},
		"unknown": {1, 7},
		"overall": {3, 57},
	}
	for _, humanJobs := range [][]int64{{40}, {10, 10, 10, 10}} {
		t.Run(fmt.Sprintf("human_jobs_%d", len(humanJobs)), func(t *testing.T) {
			got := make(map[string]totals)
			for _, change := range []struct {
				head    string
				records []string
				jobs    []int64
			}{
				{"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", []string{"agent"}, []int64{2, 3, 5}},
				{"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", []string{"human"}, humanJobs},
				{"cccccccccccccccccccccccccccccccccccccccc", nil, []int64{7}},
			} {
				category := wasteagent.Classify(change.records)
				var changeMS int64
				for i, ms := range change.jobs {
					key := wasteflake.Key{
						Repo: "fixture/project", HeadSHA: change.head, Runner: "go",
						RunID: fmt.Sprintf("%s-job-%d", change.head, i+1), RunAttemptID: "1",
						TestID: "TestSynthetic", TestAttempt: 1,
					}
					events := []wasteflake.Observation{{
						Key: key, Result: "failed", ObservedAt: "2026-01-01T00:00:00Z", DurationMS: &ms,
					}}
					report := wasteflake.Attribute(events, map[wasteflake.Key]string{key: "flaky"})
					entry := report.Entries[key]
					if report.Incomplete || len(report.MissingIdentity) != 0 || len(report.Entries) != 1 ||
						entry == nil || entry.Redeliveries != 0 || !reflect.DeepEqual(entry.Observations, events) ||
						report.KnownFlakyMS == nil || *report.KnownFlakyMS != ms {
						t.Fatalf("%s: want one complete %d ms flaky observation, got %+v", key.RunID, ms, report)
					}
					changeMS += *report.KnownFlakyMS
				}
				for _, bucket := range []string{category, "overall"} {
					sum := got[bucket]
					sum.changes++
					sum.flakyMS += changeMS
					got[bucket] = sum
				}
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("got %+v, want %+v", got, want)
			}
		})
	}
}

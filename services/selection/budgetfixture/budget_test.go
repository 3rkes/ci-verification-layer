package budgetfixture

import (
	"context"
	"reflect"
	"testing"
	"time"
)

type fakeStage struct {
	name    string
	records []int
	delay   time.Duration
	visits  int
	starts  []time.Time
}

func (s *fakeStage) run(deadline time.Time) {
	s.starts = append(s.starts, deadline)
	for i := range s.records {
		s.records[i]++
		s.visits++
	}
}

// now advances only by a completed fake stage's injected delay.
func runRequest(now, deadline time.Time, stages []fakeStage) error {
	for i := range stages {
		if !now.Before(deadline) {
			return context.DeadlineExceeded
		}
		stages[i].run(deadline)
		now = now.Add(stages[i].delay)
	}
	if !now.Before(deadline) {
		return context.DeadlineExceeded
	}
	return nil
}

func TestRequestBudget(t *testing.T) {
	const tick = time.Millisecond
	start := time.Unix(100, 0)
	for _, tc := range []struct {
		name       string
		remaining  time.Duration
		wantStarts int
		wantVisits [3]int
		wantErr    error
	}{
		{"complete", 7 * tick, 3, [3]int{8, 128, 32}, nil},
		{"already expired", -tick, 0, [3]int{}, context.DeadlineExceeded},
		{"at entry deadline", 0, 0, [3]int{}, context.DeadlineExceeded},
		{"first stage reaches deadline", 2 * tick, 1, [3]int{8}, context.DeadlineExceeded},
		{"first stage crosses deadline", tick, 1, [3]int{8}, context.DeadlineExceeded},
		{"second stage reaches deadline", 5 * tick, 2, [3]int{8, 128}, context.DeadlineExceeded},
		{"second stage crosses deadline", 4 * tick, 2, [3]int{8, 128}, context.DeadlineExceeded},
		{"last stage reaches deadline", 6 * tick, 3, [3]int{8, 128, 32}, context.DeadlineExceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stages := []fakeStage{
				{name: "changed paths", records: make([]int, 8), delay: 2 * tick},
				{name: "coverage edges", records: make([]int, 128), delay: 3 * tick},
				{name: "test candidates", records: make([]int, 32), delay: tick},
			}
			deadline := start.Add(tc.remaining)
			if got := runRequest(start, deadline, stages); got != tc.wantErr {
				t.Errorf("request error = %v, want %v", got, tc.wantErr)
			}
			for i, s := range stages {
				var want []time.Time
				wantRecord := 0
				if i < tc.wantStarts {
					want = []time.Time{deadline}
					wantRecord = 1
				}
				if !reflect.DeepEqual(s.starts, want) || s.visits != tc.wantVisits[i] {
					t.Errorf("%s: starts with deadlines %v, visits %d; want %v, %d", s.name, s.starts, s.visits, want, tc.wantVisits[i])
				}
				for j, value := range s.records {
					if value != wantRecord {
						t.Fatalf("%s record %d visited %d times, want %d", s.name, j, value, wantRecord)
					}
				}
			}
		})
	}
}

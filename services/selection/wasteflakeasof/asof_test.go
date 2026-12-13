package wasteflakeasof

import (
	"reflect"
	"testing"
	"time"
)

type occurrence struct {
	repo, run, test string
	attempt         int
}

type attempt struct {
	id      occurrence
	ended   time.Time
	outcome string
	elapsed *time.Duration
}

type revision struct {
	id                 occurrence
	available, expires time.Time
	label              string
}

type row struct {
	attempt
	classification string
}

func capture(at time.Time, runs []attempt, evidence []revision) []row {
	var rows []row
	for _, run := range runs {
		if run.ended.After(at) {
			continue
		}
		label := "unknown"
		var latest time.Time
		for _, rev := range evidence {
			if rev.id == run.id && !rev.available.After(at) && rev.available.After(latest) {
				latest = rev.available
				label = "unknown"
				if at.Before(rev.expires) {
					label = rev.label
				}
			}
		}
		rows = append(rows, row{run, label})
	}
	return rows
}

func TestClassificationAtCapture(t *testing.T) {
	at := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	failed := occurrence{"synthetic-a", "run-1", "case-a", 1}
	retry := failed
	retry.attempt = 2
	foreign := failed
	foreign.repo = "synthetic-b"
	zero := time.Duration(0)
	runs := []attempt{
		{failed, at.Add(-2 * time.Hour), "failed", nil},
		{retry, at.Add(-time.Hour), "passed", &zero},
	}
	valid := revision{failed, at.Add(-time.Minute), at.Add(time.Hour), "flaky"}
	later := revision{failed, at.Add(time.Minute), valid.expires, "non-flaky"}
	stale := revision{failed, at.Add(-time.Hour), at, "flaky"}
	other := revision{foreign, valid.available, valid.expires, "flaky"}
	for _, tc := range []struct {
		name      string
		captured  time.Time
		revisions []revision
		want      string
	}{
		{"absent", at, nil, "unknown"},
		{"late only", at, []revision{later}, "unknown"},
		{"expired", at, []revision{stale}, "unknown"},
		{"foreign repository", at, []revision{other}, "unknown"},
		{"in scope", at, []revision{valid}, "flaky"},
		{"older report after correction", at, []revision{later, valid}, "flaky"},
		{"new report at correction", later.available, []revision{later, valid}, "non-flaky"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := []row{{runs[0], tc.want}, {runs[1], "unknown"}}
			if got := capture(tc.captured, runs, tc.revisions); !reflect.DeepEqual(got, want) {
				t.Fatalf("captured rows = %+v, want %+v", got, want)
			}
		})
	}
}

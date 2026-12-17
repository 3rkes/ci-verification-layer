package wastehistoryfetch_test

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

type windowConflictTransport struct {
	pages    transport
	requests []string
}

func (w *windowConflictTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	w.requests = append(w.requests, r.Method+" "+r.URL.RequestURI())
	return w.pages.RoundTrip(r)
}

func TestWindowConflict(t *testing.T) {
	parent := run{ID: 1, Attempts: 1, Workflow: "wf", Created: window.From.Add(-time.Minute).Format(time.RFC3339)}
	inside := item("1", window.From.Format(time.RFC3339Nano))
	inside.End = window.From.Add(time.Minute).Format(time.RFC3339Nano)
	outside := inside
	outside.Start = window.From.Add(-time.Nanosecond).Format(time.RFC3339Nano)
	distinct := outside
	distinct.ID = "3"
	sibling := inside
	sibling.ID = "2"
	sibling.Start = window.From.Add(time.Second).Format(time.RFC3339Nano)

	boundaryRow := history.Observation{Repo: repo, Workflow: parent.Workflow, Key: history.Key{Run: 1, Attempt: 1, Job: 1}, Job: inside}
	siblingRow := history.Observation{Repo: repo, Workflow: parent.Workflow, Key: history.Key{Run: 1, Attempt: 1, Job: 2}, Job: sibling}
	const runs = root + "?page=1"
	const second = root + "/1/attempts/1/jobs?page=2"
	wantRequests := []string{"GET " + runs, "GET " + first, "GET " + second}

	for _, tc := range []struct {
		name   string
		a, b   history.Job
		reason string
		want   []history.Observation
	}{
		{"outside_first", outside, inside, "conflict", []history.Observation{siblingRow}},
		{"inside_first", inside, outside, "conflict", []history.Observation{siblingRow}},
		{"distinct_outside_id", distinct, inside, "", []history.Observation{boundaryRow, siblingRow}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tr := &windowConflictTransport{pages: transport{
				runs:   pg(0, 0, 1, true, []run{parent}),
				first:  pg(1, 1, 1, false, []history.Job{tc.a}),
				second: pg(1, 1, 2, true, []history.Job{tc.b, sibling}),
			}}
			got := history.ListJobAttempts(context.Background(), window, tr, true, limits)
			if !slices.Equal(tr.requests, wantRequests) {
				t.Errorf("requests = %q, want %q", tr.requests, wantRequests)
			}
			if got.Calls != len(tr.requests) {
				t.Errorf("reported %d calls, observed %d", got.Calls, len(tr.requests))
			}
			if got.Complete != (tc.reason == "") || got.Reason != tc.reason {
				t.Errorf("complete = %t, reason = %q, want %t, %q", got.Complete, got.Reason, tc.reason == "", tc.reason)
			}
			if !slices.Equal(got.Records, tc.want) {
				t.Errorf("records = %+v, want %+v", got.Records, tc.want)
			}
		})
	}
}

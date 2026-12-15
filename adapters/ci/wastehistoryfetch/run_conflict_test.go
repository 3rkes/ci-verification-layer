package wastehistoryfetch_test

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

type runConflictTransport struct {
	transport
	requests []string
}

func (t *runConflictTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	t.requests = append(t.requests, r.URL.RequestURI())
	return t.transport.RoundTrip(r)
}

func TestReaderSkipsConflictingRunAndTraversesSibling(t *testing.T) {
	created := from.Format(time.RFC3339)
	parent := run{ID: 1, Attempts: 1, Workflow: "build", Created: created}
	conflict := parent
	conflict.Workflow = "deploy"
	sibling := run{ID: 2, Attempts: 1, Workflow: "lint", Created: created}
	job := item("7", created)
	job.End = from.Add(time.Minute).Format(time.RFC3339)

	const page1 = root + "?page=1"
	const page2 = root + "?page=2"
	const siblingJobs = root + "/2/attempts/1/jobs?page=1"
	tr := &runConflictTransport{transport: transport{
		page1:       pg(0, 0, 1, false, []run{parent}),
		page2:       pg(0, 0, 2, true, []run{conflict, sibling}),
		siblingJobs: pg(2, 1, 1, true, []history.Job{job}),
	}}

	got := history.ListJobAttempts(context.Background(), window, tr, true, limits)

	if want := []string{page1, page2, siblingJobs}; !slices.Equal(tr.requests, want) {
		t.Errorf("requests = %v, want %v", tr.requests, want)
	}
	if got.Complete || got.Reason != "conflict" {
		t.Errorf("Complete = %t, Reason = %q, want false and conflict", got.Complete, got.Reason)
	}
	if len(got.Records) != 1 {
		t.Fatalf("records = %+v, want one sibling observation", got.Records)
	}
	row := got.Records[0]
	wantKey := history.Key{Run: sibling.ID, Attempt: 1, Job: 7}
	if row.Key != wantKey || row.Workflow != sibling.Workflow || row.Repo != repo || row.Job != job {
		t.Errorf("observation = %+v, want repo %q workflow %q key %+v job %+v",
			row, repo, sibling.Workflow, wantKey, job)
	}
}

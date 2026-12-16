package wastehistoryfetch_test

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

type denialTrace struct {
	pages transport
	uris  []string
}

func (d *denialTrace) RoundTrip(req *http.Request) (*http.Response, error) {
	d.uris = append(d.uris, req.URL.RequestURI())
	return d.pages.RoundTrip(req)
}

func TestReaderStopsSiblingRequestsAfterDenial(t *testing.T) {
	const roster = root + "?page=1"
	const secondPage = root + "/1/attempts/1/jobs?page=2"
	const sibling = root + "/2/attempts/1/jobs?page=1"

	stamp := window.From.Format(time.RFC3339)
	parents := []run{
		{ID: 1, Attempts: 1, Workflow: "build", Created: stamp},
		{ID: 2, Attempts: 1, Workflow: "lint", Created: stamp},
	}
	verified := item("7", stamp)
	want := history.Observation{
		Repo: repo, Workflow: "build",
		Key: history.Key{Run: 1, Attempt: 1, Job: 7}, Job: verified,
	}
	for _, status := range []int{http.StatusForbidden, http.StatusTooManyRequests} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			trace := &denialTrace{pages: transport{
				roster:     pg(0, 0, 1, true, parents),
				first:      pg(1, 1, 1, false, []history.Job{verified}),
				secondPage: {status: status},
				sibling:    pg(2, 1, 1, true, []history.Job{item("8", stamp)}),
			}}
			got := history.ListJobAttempts(context.Background(), window, trace, true, limits)
			wantURIs := []string{roster, first, secondPage}
			if !slices.Equal(trace.uris, wantURIs) || got.Calls != len(wantURIs) {
				t.Errorf("requests = %q, Calls = %d, want %q", trace.uris, got.Calls, wantURIs)
			}
			if got.Complete || got.Reason != "limited_or_denied" {
				t.Errorf("Complete = %t, Reason = %q, want false and limited_or_denied", got.Complete, got.Reason)
			}
			if !slices.Equal(got.Records, []history.Observation{want}) {
				t.Errorf("records = %+v, want only %+v", got.Records, want)
			}
		})
	}
}

package wastehistoryfetch_test

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

type nilResponseTransport func(*http.Request) (*http.Response, error)

func (f nilResponseTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestReaderPreservesVerifiedJobOnNilResponse(t *testing.T) {
	const terminal = root + "/1/attempts/1/jobs?page=2"
	start := from.Format(time.RFC3339)
	job := history.Job{ID: "7", Status: "completed", Start: start, End: from.Add(time.Minute).Format(time.RFC3339), Runner: "linux"}
	pages := transport{
		root + "?page=1": pg(0, 0, 1, true, []run{{ID: 1, Attempts: 1, Workflow: "wf", Created: start}}),
		first:            pg(1, 1, 1, false, []history.Job{job}),
	}
	want := history.Observation{Repo: repo, Workflow: "wf", Key: history.Key{Run: 1, Attempt: 1, Job: 7}, Job: job}
	wantRequests := []string{root + "?page=1", first, terminal}
	for _, tc := range []struct {
		name string
		resp *http.Response
	}{
		{"nilResponse", nil},
		{"nilBody", &http.Response{StatusCode: http.StatusOK}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests []string
			rt := nilResponseTransport(func(r *http.Request) (*http.Response, error) {
				path := r.URL.RequestURI()
				requests = append(requests, path)
				if path == terminal {
					return tc.resp, nil
				}
				return pages.RoundTrip(r)
			})
			got := history.ListJobAttempts(context.Background(), window, rt, true, limits)
			if got.Complete || got.Reason != "malformed" {
				t.Errorf("complete=%t reason=%q, want false and malformed", got.Complete, got.Reason)
			}
			if len(got.Records) != 1 || got.Records[0] != want {
				t.Errorf("records = %+v, want only %+v", got.Records, want)
			}
			if !slices.Equal(requests, wantRequests) || got.Calls != len(wantRequests) {
				t.Errorf("requests = %v, calls = %d, want %v", requests, got.Calls, wantRequests)
			}
		})
	}
}

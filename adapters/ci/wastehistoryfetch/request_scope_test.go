package wastehistoryfetch_test

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

type requestScopeTransport func(*http.Request) (*http.Response, error)

func (f requestScopeTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestReplayRequestSurvivesCallerMutation(t *testing.T) {
	const last = root + "/1/attempts/2/jobs?page=2"
	for _, tc := range []struct {
		name        string
		foreignEcho bool
	}{
		{"caller changes repository and both bounds", false},
		{"later page echoes the changed repository", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			issued := window
			caller := issued
			pages := fixture()
			atStart := item("1", issued.From.Format(time.RFC3339Nano))
			beforeEnd := item("2", issued.To.Add(-time.Nanosecond).Format(time.RFC3339Nano))
			atEnd := item("3", issued.To.Format(time.RFC3339Nano))
			pages[last] = pg(1, 2, 2, true, []history.Job{beforeEnd, atEnd})
			var requests []string
			inert := requestScopeTransport(func(r *http.Request) (*http.Response, error) {
				path := r.URL.RequestURI()
				requests = append(requests, path)
				if path == retry {
					caller.Repo = "fixture/other"
					caller.From = issued.From.Add(time.Nanosecond)
					caller.To = issued.To.Add(time.Nanosecond)
					if tc.foreignEcho {
						p := pages[last]
						p.body = strings.Replace(p.body, `"Repo":"fixture/one"`, `"Repo":"fixture/other"`, 1)
						pages[last] = p
					}
				}
				return pages.RoundTrip(r)
			})
			got := history.ListJobAttempts(context.Background(), caller, inert, true, limits)
			wantRequests := []string{root + "?page=1", root + "?page=2", first, retry, last}
			if !slices.Equal(requests, wantRequests) || got.Calls != len(wantRequests) {
				t.Fatalf("requests = %v, calls = %d, want %v", requests, got.Calls, wantRequests)
			}
			want := []history.Observation{{Repo: issued.Repo, Workflow: "wf", Key: history.Key{Run: 1, Attempt: 2, Job: 1}, Job: atStart}}
			wantReason := "malformed"
			if !tc.foreignEcho {
				wantReason = ""
				want = append(want, history.Observation{Repo: issued.Repo, Workflow: "wf", Key: history.Key{Run: 1, Attempt: 2, Job: 2}, Job: beforeEnd})
			}
			if got.Complete != !tc.foreignEcho || got.Reason != wantReason || !slices.Equal(got.Records, want) {
				t.Fatalf("complete = %t, reason = %q, records = %+v; want complete = %t, reason = %q, records = %+v", got.Complete, got.Reason, got.Records, !tc.foreignEcho, wantReason, want)
			}
		})
	}
}

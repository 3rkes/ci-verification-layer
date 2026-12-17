package wastehistoryrosterdenial_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	reader "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestListJobAttemptsRosterPageTwo(t *testing.T) {
	from := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	q := reader.Query{Repo: "fixture/one", From: from, To: from.Add(30 * 24 * time.Hour)}
	budget := reader.Budget{Requests: 8, Pages: 5, Elapsed: time.Minute}
	const root = "GET https://history.invalid/repos/fixture/one/actions/runs"
	const first = root + "?page=1"
	const second = root + "?page=2"
	const jobs11 = root + "/11/attempts/1/jobs?page=1"
	const jobs22 = root + "/22/attempts/1/jobs?page=1"
	const jobPage = `{"Repo":"fixture/one","Run":%d,"Attempt":1,"Page":1,"Final":true,"Rows":[
  {"ID":"%d","Status":"completed","Start":"2026-04-02T01:00:00Z","End":"2026-04-02T01:02:00Z","Runner":"linux"}
 ]}`
	const invalidParent = `{"ID":33,"Attempts":1,"Workflow":"","Created":"2026-04-02T00:59:00Z"},`
	bodies := map[string]string{
		first: `{"Repo":"fixture/one","Run":0,"Attempt":0,"Page":1,"Final":false,"Rows":[
  {"ID":11,"Attempts":1,"Workflow":"ci","Created":"2026-04-02T00:59:00Z"},
  %s{"ID":22,"Attempts":1,"Workflow":"ci","Created":"2026-04-02T00:59:00Z"}
 ]}`,
		second: `{"Repo":"fixture/one","Run":0,"Attempt":0,"Page":2,"Final":true,"Rows":[]}`,
		jobs11: fmt.Sprintf(jobPage, 11, 101),
		jobs22: fmt.Sprintf(jobPage, 22, 202),
	}
	for _, tc := range []struct {
		name        string
		extraParent string
		status      int
		reason      string
	}{
		{"Forbidden403", "", http.StatusForbidden, "limited_or_denied"},
		{"TooManyRequests429", "", http.StatusTooManyRequests, "limited_or_denied"},
		{"TerminalVisitsBothParents", "", http.StatusOK, ""},
		{"MalformedBeforeForbidden403", invalidParent, http.StatusForbidden, "malformed"},
		{"MalformedBeforeTooManyRequests429", invalidParent, http.StatusTooManyRequests, "malformed"},
		{"MalformedThenTerminalVisitsVerifiedSiblings", invalidParent, http.StatusOK, "malformed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var trace []string
			rt := transport(func(r *http.Request) (*http.Response, error) {
				key := r.Method + " " + r.URL.String()
				trace = append(trace, key)
				body, ok := bodies[key]
				if !ok {
					return nil, fmt.Errorf("unexpected request %q", key)
				}
				status := http.StatusOK
				if key == first {
					body = fmt.Sprintf(body, tc.extraParent)
				}
				if key == second {
					status = tc.status
				}
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			got := reader.ListJobAttempts(context.Background(), q, rt, true, budget)
			wantTrace := []string{first, second}
			var wantKeys []reader.Key
			if tc.status == http.StatusOK {
				wantTrace = append(wantTrace, jobs11, jobs22)
				wantKeys = []reader.Key{{Run: 11, Attempt: 1, Job: 101}, {Run: 22, Attempt: 1, Job: 202}}
			}
			if !slices.Equal(trace, wantTrace) || got.Calls != len(wantTrace) {
				t.Errorf("Calls=%d trace=%q, want %d calls %q", got.Calls, trace, len(wantTrace), wantTrace)
			}
			if got.Complete != (tc.reason == "") || got.Reason != tc.reason {
				t.Errorf("Complete=%t Reason=%q, want Complete=%t Reason=%q", got.Complete, got.Reason, tc.reason == "", tc.reason)
			}
			var keys []reader.Key
			for _, rec := range got.Records {
				keys = append(keys, rec.Key)
			}
			if !slices.Equal(keys, wantKeys) {
				t.Errorf("record keys=%v, want %v", keys, wantKeys)
			}
		})
	}
}

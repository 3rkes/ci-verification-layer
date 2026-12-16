package wastehistorystartproof_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestReaderStartEvidence(t *testing.T) {
	from := time.Date(2025, 2, 1, 0, 0, 0, 0, time.UTC)
	query := history.Query{Repo: "fixture/one", From: from, To: from.Add(30 * 24 * time.Hour)}
	budget := history.Budget{Requests: 100, Pages: 10, Elapsed: time.Minute}
	const root = "GET https://history.invalid/repos/fixture/one/actions/runs"
	wantRequests := []string{root + "?page=1", root + "/42/attempts/1/jobs?page=1"}
	const runs = `{"Repo":"fixture/one","Run":0,"Attempt":0,"Page":1,"Final":true,"Rows":[
{"ID":42,"Attempts":1,"Workflow":"ci","Created":"2025-02-14T09:00:00Z"}]}`
	const jobs = `{"Repo":"fixture/one","Run":42,"Attempt":1,"Page":1,"Final":true,"Rows":[
{"ID":"7","Status":"completed","Start":%q,"End":"2025-02-14T09:10:00Z","Runner":"linux"},
{"ID":"8","Status":"completed","Start":"2025-02-14T09:12:00Z","End":"2025-02-14T09:15:00Z","Runner":"macos"}]}`

	candidate := history.Observation{
		Repo: "fixture/one", Workflow: "ci", Key: history.Key{Run: 42, Attempt: 1, Job: 7},
		Job: history.Job{ID: "7", Status: "completed", Start: "2025-02-14T09:05:00Z", End: "2025-02-14T09:10:00Z", Runner: "linux"},
	}
	sibling := history.Observation{
		Repo: "fixture/one", Workflow: "ci", Key: history.Key{Run: 42, Attempt: 1, Job: 8},
		Job: history.Job{ID: "8", Status: "completed", Start: "2025-02-14T09:12:00Z", End: "2025-02-14T09:15:00Z", Runner: "macos"},
	}
	for _, tc := range []struct {
		name, start string
		complete    bool
	}{
		{"empty", "", false},
		{"impossible_date", "2025-02-30T09:05:00Z", false},
		{"zero_offset", "2025-02-14T09:05:00+00:00", false},
		{"canonical", "2025-02-14T09:05:00Z", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests []string
			transport := transportFunc(func(r *http.Request) (*http.Response, error) {
				request := r.Method + " " + r.URL.String()
				requests = append(requests, request)
				var body string
				switch request {
				case wantRequests[0]:
					body = runs
				case wantRequests[1]:
					body = fmt.Sprintf(jobs, tc.start)
				default:
					return nil, fmt.Errorf("unexpected request %s", request)
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			got := history.ListJobAttempts(context.Background(), query, transport, true, budget)
			if !reflect.DeepEqual(requests, wantRequests) || got.Calls != len(requests) {
				t.Errorf("requests = %q, reported calls = %d, want %q", requests, got.Calls, wantRequests)
			}
			want := history.Result{Records: []history.Observation{sibling}, Reason: "unknown_start", Calls: 2}
			if tc.complete {
				want = history.Result{Records: []history.Observation{candidate, sibling}, Complete: true, Calls: 2}
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("ListJobAttempts() = %+v, want %+v", got, want)
			}
		})
	}
}

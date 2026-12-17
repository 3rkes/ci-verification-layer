package wastehistoryfirstfailure_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestReaderFirstFailure(t *testing.T) {
	from := time.Date(2026, time.November, 1, 0, 0, 0, 0, time.UTC)
	query := history.Query{Repo: "fixture/one", From: from, To: from.AddDate(0, 0, 30)}
	budget := history.Budget{Requests: 100, Pages: 100, Elapsed: time.Minute}
	const root = "GET https://history.invalid/repos/fixture/one/actions/runs"
	wantTrace := []string{
		root + "?page=1",
		root + "/7/attempts/1/jobs?page=1",
		root + "/7/attempts/2/jobs?page=1",
	}
	const runs = `{"Repo":"fixture/one","Run":0,"Attempt":0,"Page":1,"Final":true,"Rows":[
 {"ID":7,"Attempts":2,"Workflow":"build","Created":"2026-11-02T00:00:00Z"},
 {"ID":8,"Attempts":1,"Workflow":"sibling","Created":"2026-11-03T00:00:00Z"}
 ]}`
	const jobs = `{"Repo":"fixture/one","Run":7,"Attempt":1,"Page":1,"Final":true,"Rows":[
 {"ID":"%s","Status":"completed","Start":"2026-11-02T00:01:00Z","End":"2026-11-02T00:02:00Z","Runner":"linux"},
 {"ID":"11","Status":"completed","Start":"2026-11-02T00:03:00Z","End":"2026-11-02T00:04:00Z","Runner":"linux"}
 ]}`
	valid := history.Observation{Repo: "fixture/one", Workflow: "build",
		Key: history.Key{Run: 7, Attempt: 1, Job: 11},
		Job: history.Job{ID: "11", Status: "completed", Start: "2026-11-02T00:03:00Z", End: "2026-11-02T00:04:00Z", Runner: "linux"}}
	repaired := history.Observation{Repo: "fixture/one", Workflow: "build",
		Key: history.Key{Run: 7, Attempt: 1, Job: 10},
		Job: history.Job{ID: "10", Status: "completed", Start: "2026-11-02T00:01:00Z", End: "2026-11-02T00:02:00Z", Runner: "linux"}}

	for _, tc := range []struct {
		id, reason string
		records    []history.Observation
	}{
		{"bad", "malformed", []history.Observation{valid}},
		{"10", "limited_or_denied", []history.Observation{repaired, valid}},
	} {
		t.Run(tc.reason, func(t *testing.T) {
			var trace []string
			tr := transport(func(r *http.Request) (*http.Response, error) {
				call := r.Method + " " + r.URL.String()
				trace = append(trace, call)
				status, body := http.StatusOK, ""
				switch call {
				case wantTrace[0]:
					body = runs
				case wantTrace[1]:
					body = fmt.Sprintf(jobs, tc.id)
				case wantTrace[2]:
					status = http.StatusForbidden
				default:
					return nil, fmt.Errorf("unexpected request %s", call)
				}
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			got := history.ListJobAttempts(context.Background(), query, tr, true, budget)
			if !slices.Equal(trace, wantTrace) || got.Calls != len(trace) {
				t.Errorf("trace = %q, Calls = %d, want %q and %d calls", trace, got.Calls, wantTrace, len(wantTrace))
			}
			if got.Complete || got.Reason != tc.reason {
				t.Errorf("Complete = %t, Reason = %q, want false and %q", got.Complete, got.Reason, tc.reason)
			}
			if !slices.Equal(got.Records, tc.records) {
				t.Errorf("records = %+v, want %+v", got.Records, tc.records)
			}
		})
	}
}

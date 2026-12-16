package wastehistorypageecho_test

import (
	"context"
	"encoding/json"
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

func (f transport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestReaderPageEcho(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	query := history.Query{Repo: "fixture/one", From: from, To: from.AddDate(0, 0, 30)}
	budget := history.Budget{Requests: 20, Pages: 10, Elapsed: time.Minute}

	const runs = "GET https://history.invalid/repos/fixture/one/actions/runs"
	const jobs = runs + "/7/attempts/1/jobs"
	wantRequests := []string{runs + "?page=1", jobs + "?page=1", jobs + "?page=2"}
	const runPage = `{"Repo":"fixture/one","Run":0,"Attempt":0,"Page":1,"Final":true,"Rows":[{"ID":7,"Attempts":1,"Workflow":"build","Created":"2026-01-02T00:00:00Z"}]}`
	observation := func(id int) history.Observation {
		return history.Observation{
			Repo: query.Repo, Workflow: "build", Key: history.Key{Run: 7, Attempt: 1, Job: id},
			Job: history.Job{ID: fmt.Sprint(id), Status: "completed", Runner: "linux", Start: "2026-01-02T00:01:00Z", End: "2026-01-02T00:02:00Z"},
		}
	}
	first, second := observation(11), observation(12)
	jobPage := func(page int, final bool, job history.Job) string {
		data, err := json.Marshal(job)
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprintf(`{"Repo":"fixture/one","Run":7,"Attempt":1,"Page":%d,"Final":%t,"Rows":[%s]}`, page, final, data)
	}

	for _, tc := range []struct {
		echo    int
		reason  string
		records []history.Observation
	}{
		{1, "malformed", []history.Observation{first}},
		{3, "malformed", []history.Observation{first}},
		{2, "", []history.Observation{first, second}},
	} {
		bodies := []string{runPage, jobPage(1, false, first.Job), jobPage(tc.echo, true, second.Job)}
		t.Run(fmt.Sprintf("page_2_echoes_%d", tc.echo), func(t *testing.T) {
			var requests []string
			rt := transport(func(req *http.Request) (*http.Response, error) {
				i := len(requests)
				requests = append(requests, req.Method+" "+req.URL.String())
				if i >= len(bodies) || requests[i] != wantRequests[i] {
					return nil, fmt.Errorf("unexpected request %s", requests[i])
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(bodies[i]))}, nil
			})
			got := history.ListJobAttempts(context.Background(), query, rt, true, budget)
			if !slices.Equal(requests, wantRequests) || got.Calls != len(requests) {
				t.Errorf("requests = %q, Calls = %d, want %q and matching count", requests, got.Calls, wantRequests)
			}
			if got.Reason != tc.reason || got.Complete != (tc.reason == "") || !slices.Equal(got.Records, tc.records) {
				t.Errorf("got %+v, want reason %q, complete %t, records %+v", got, tc.reason, tc.reason == "", tc.records)
			}
		})
	}
}

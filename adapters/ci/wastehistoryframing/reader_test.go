package wastehistoryframing_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestReaderSingleDocument(t *testing.T) {
	const runs = "GET https://history.invalid/repos/fixture/one/actions/runs"
	const jobs = runs + "/7/attempts/1/jobs"
	wantTrace := []string{runs + "?page=1", jobs + "?page=1", jobs + "?page=2"}
	from := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	query := history.Query{Repo: "fixture/one", From: from, To: from.Add(30 * 24 * time.Hour)}
	budget := history.Budget{Requests: 100, Pages: 100, Elapsed: time.Minute}

	const runPage = `{"Repo":"fixture/one","Run":0,"Attempt":0,"Page":1,"Final":true,
 "Rows":[{"ID":7,"Attempts":1,"Workflow":"build","Created":"2025-01-02T00:00:00Z"}]}`
	jobPage := func(page, id int, final bool) string {
		return fmt.Sprintf(`{"Repo":"fixture/one","Run":7,"Attempt":1,"Page":%d,"Final":%t,
 "Rows":[{"ID":"%d","Status":"completed","Start":"2025-01-02T00:01:00Z","End":"2025-01-02T00:02:00Z","Runner":"linux"}]}`, page, final, id)
	}
	observation := func(id int) history.Observation {
		return history.Observation{
			Repo: "fixture/one", Workflow: "build", Key: history.Key{Run: 7, Attempt: 1, Job: id},
			Job: history.Job{ID: strconv.Itoa(id), Status: "completed", Start: "2025-01-02T00:01:00Z", End: "2025-01-02T00:02:00Z", Runner: "linux"},
		}
	}
	first, last := observation(101), observation(102)
	for _, tc := range []struct {
		name, suffix, reason string
		records              []history.Observation
	}{
		{"second_object", "\n" + jobPage(2, 103, true), "malformed", []history.Observation{first}},
		{"garbage", "\n!", "malformed", []history.Observation{first}},
		{"whitespace", " \t\r\n", "", []history.Observation{first, last}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bodies := []string{runPage, jobPage(1, 101, false), jobPage(2, 102, true) + tc.suffix}
			var trace []string
			tr := transport(func(r *http.Request) (*http.Response, error) {
				i := len(trace)
				trace = append(trace, r.Method+" "+r.URL.String())
				if i >= len(bodies) || trace[i] != wantTrace[i] {
					return nil, fmt.Errorf("unexpected request %s", trace[i])
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(bodies[i]))}, nil
			})
			got := history.ListJobAttempts(context.Background(), query, tr, true, budget)
			if !slices.Equal(trace, wantTrace) || got.Calls != len(trace) {
				t.Errorf("trace %q, Calls %d, want %q with matching count", trace, got.Calls, wantTrace)
			}
			if got.Complete != (tc.reason == "") || got.Reason != tc.reason || !slices.Equal(got.Records, tc.records) {
				t.Errorf("got %+v, want Complete=%t Reason=%q Records=%+v", got, tc.reason == "", tc.reason, tc.records)
			}
		})
	}
}

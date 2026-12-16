package wastehistoryemptymiddle_test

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

func TestReaderEmptyMiddlePage(t *testing.T) {
	from := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	q := reader.Query{Repo: "fixture/one", From: from, To: from.Add(30 * 24 * time.Hour)}
	budget := reader.Budget{Requests: 8, Pages: 5, Elapsed: time.Minute}
	const runs = "GET https://history.invalid/repos/fixture/one/actions/runs"
	const jobs = runs + "/42/attempts/1/jobs?page="
	requests := []string{runs + "?page=1", jobs + "1", jobs + "2", jobs + "3"}
	const page = `{"Repo":"fixture/one","Run":42,"Attempt":1,"Page":%d,"Final":%t,"Rows":%s}`
	const row = `[{"ID":"%d","Status":"completed","Start":"2026-04-02T01:00:00Z","End":"2026-04-02T01:02:00Z","Runner":"linux"}]`

	for _, tc := range []struct {
		name, rows string
		final      bool
		wantCalls  int
		wantJobs   []int
		reason     string
	}{
		{"empty continues", "[]", false, 4, []int{101, 303}, ""},
		{"empty final stops", "[]", true, 3, []int{101}, ""},
		{"null is malformed", "null", false, 3, []int{101}, "malformed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bodies := map[string]string{
				requests[0]: `{"Repo":"fixture/one","Run":0,"Attempt":0,"Page":1,"Final":true,"Rows":[{"ID":42,"Attempts":1,"Workflow":"ci","Created":"2026-04-02T00:59:00Z"}]}`,
				requests[1]: fmt.Sprintf(page, 1, false, fmt.Sprintf(row, 101)),
				requests[2]: fmt.Sprintf(page, 2, tc.final, tc.rows),
				requests[3]: fmt.Sprintf(page, 3, true, fmt.Sprintf(row, 303)),
			}
			var trace []string
			rt := transport(func(r *http.Request) (*http.Response, error) {
				key := r.Method + " " + r.URL.String()
				trace = append(trace, key)
				body, ok := bodies[key]
				if !ok {
					return nil, fmt.Errorf("unexpected request %q", key)
				}
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			got := reader.ListJobAttempts(context.Background(), q, rt, true, budget)
			if want := requests[:tc.wantCalls]; !slices.Equal(trace, want) || got.Calls != len(trace) {
				t.Errorf("Calls=%d trace=%q, want %q", got.Calls, trace, want)
			}
			if got.Complete != (tc.reason == "") || got.Reason != tc.reason {
				t.Errorf("Complete=%t Reason=%q, want Complete=%t Reason=%q", got.Complete, got.Reason, tc.reason == "", tc.reason)
			}
			if len(got.Records) != len(tc.wantJobs) {
				t.Fatalf("records=%+v, want jobs %v", got.Records, tc.wantJobs)
			}
			for i, id := range tc.wantJobs {
				rec := got.Records[i]
				want := reader.Key{Run: 42, Attempt: 1, Job: id}
				if rec.Key != want || rec.Job.ID != fmt.Sprint(id) || rec.Repo != q.Repo || rec.Workflow != "ci" {
					t.Errorf("record %d=%+v, want fixture/one ci %+v", i, rec, want)
				}
			}
		})
	}
}

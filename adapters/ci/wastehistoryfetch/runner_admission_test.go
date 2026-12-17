package wastehistoryfetch_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	fetch "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

type runnerAdmissionTransport struct {
	pages map[string]string
	trace []string
}

func (tr *runnerAdmissionTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	call := req.Method + " " + req.URL.String()
	tr.trace = append(tr.trace, call)
	body, ok := tr.pages[call]
	if !ok {
		return nil, fmt.Errorf("unexpected request %s", call)
	}
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
}

func TestReaderRunnerAdmission(t *testing.T) {
	const runs = "GET https://history.invalid/repos/fixture/one/actions/runs"
	wantTrace := []string{runs + "?page=1", runs + "/42/attempts/1/jobs?page=1"}
	const runPage = `{"Repo":"fixture/one","Run":0,"Attempt":0,"Page":1,"Final":true,"Rows":[
 {"ID":42,"Attempts":1,"Workflow":"checks","Created":"2026-01-10T10:00:00Z"}]}`
	const jobsPage = `{"Repo":"fixture/one","Run":42,"Attempt":1,"Page":1,"Final":true,"Rows":[
 {"ID":"71","Status":"completed","Start":"2026-01-10T10:01:00Z","End":"2026-01-10T10:04:00Z","Runner":"linux"},
 {"ID":"72","Status":"completed","Start":"2026-01-10T10:02:00Z","End":"2026-01-10T10:06:00Z","Runner":%q}]}`

	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	query := fetch.Query{Repo: "fixture/one", From: from, To: from.AddDate(0, 0, 30)}
	budget := fetch.Budget{Requests: 5, Pages: 3, Elapsed: time.Minute}
	both := []fetch.Observation{
		{Repo: "fixture/one", Workflow: "checks", Key: fetch.Key{Run: 42, Attempt: 1, Job: 71},
			Job: fetch.Job{ID: "71", Status: "completed", Start: "2026-01-10T10:01:00Z", End: "2026-01-10T10:04:00Z", Runner: "linux"}},
		{Repo: "fixture/one", Workflow: "checks", Key: fetch.Key{Run: 42, Attempt: 1, Job: 72},
			Job: fetch.Job{ID: "72", Status: "completed", Start: "2026-01-10T10:02:00Z", End: "2026-01-10T10:06:00Z", Runner: "unknown"}},
	}
	for _, tc := range []struct {
		name, runner string
		complete     bool
		reason       string
		records      []fetch.Observation
	}{
		{"unknown", "unknown", true, "", both},
		{"empty", "", false, "malformed", both[:1]},
		{"unsupported", "unsupported", false, "malformed", both[:1]},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tr := &runnerAdmissionTransport{pages: map[string]string{
				wantTrace[0]: runPage,
				wantTrace[1]: fmt.Sprintf(jobsPage, tc.runner),
			}}
			got := fetch.ListJobAttempts(context.Background(), query, tr, true, budget)
			if !slices.Equal(tr.trace, wantTrace) || got.Calls != len(tr.trace) {
				t.Errorf("Calls=%d trace=%q, want %d calls %q", got.Calls, tr.trace, len(wantTrace), wantTrace)
			}
			if got.Complete != tc.complete || got.Reason != tc.reason {
				t.Errorf("Complete=%t Reason=%q, want %t %q", got.Complete, got.Reason, tc.complete, tc.reason)
			}
			if !slices.Equal(got.Records, tc.records) {
				t.Errorf("Records=%+v, want %+v", got.Records, tc.records)
			}
		})
	}
}

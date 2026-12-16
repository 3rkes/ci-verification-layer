package wastehistoryredirect_test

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

type transport struct {
	status int
	trace  []string
}

const runs = "GET https://history.invalid/repos/fixture/one/actions/runs"
const jobs = runs + "/42/attempts/1/jobs"

func (tr *transport) RoundTrip(req *http.Request) (*http.Response, error) {
	call := req.Method + " " + req.URL.String()
	tr.trace = append(tr.trace, call)
	resp := &http.Response{Request: req, StatusCode: http.StatusOK, Header: make(http.Header)}
	var body string
	switch call {
	case runs + "?page=1":
		body = `{"Repo":"fixture/one","Run":0,"Attempt":0,"Page":1,"Final":true,"Rows":[
 {"ID":42,"Attempts":1,"Workflow":"ci","Created":"2026-01-02T00:00:00Z"}]}`
	case jobs + "?page=1":
		body = `{"Repo":"fixture/one","Run":42,"Attempt":1,"Page":1,"Final":false,"Rows":[
 {"ID":"10","Status":"completed","Start":"2026-01-02T01:00:00Z","End":"2026-01-02T01:01:00Z","Runner":"linux"}]}`
	case jobs + "?page=2":
		resp.StatusCode = tr.status
		resp.Header.Set("Location", "https://foreign.invalid/jobs")
		body = `{"Repo":"fixture/one","Run":42,"Attempt":1,"Page":2,"Final":true,"Rows":[
 {"ID":"99","Status":"completed","Start":"2026-01-02T02:00:00Z","End":"2026-01-02T02:01:00Z","Runner":"windows"}]}`
	default:
		return nil, fmt.Errorf("unexpected request %q", call)
	}
	resp.Body = io.NopCloser(strings.NewReader(body))
	return resp, nil
}

func TestReaderRedirectPage(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	query := reader.Query{Repo: "fixture/one", From: from, To: from.Add(30 * 24 * time.Hour)}
	budget := reader.Budget{Requests: 8, Pages: 4, Elapsed: 3 * time.Second}
	wantTrace := []string{runs + "?page=1", jobs + "?page=1", jobs + "?page=2"}
	prior := reader.Observation{
		Repo: query.Repo, Workflow: "ci", Key: reader.Key{Run: 42, Attempt: 1, Job: 10},
		Job: reader.Job{ID: "10", Status: "completed", Start: "2026-01-02T01:00:00Z", End: "2026-01-02T01:01:00Z", Runner: "linux"},
	}
	sentinel := reader.Observation{
		Repo: query.Repo, Workflow: "ci", Key: reader.Key{Run: 42, Attempt: 1, Job: 99},
		Job: reader.Job{ID: "99", Status: "completed", Start: "2026-01-02T02:00:00Z", End: "2026-01-02T02:01:00Z", Runner: "windows"},
	}
	for _, status := range []int{302, 307, 200} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			tr := &transport{status: status}
			got := reader.ListJobAttempts(context.Background(), query, tr, true, budget)
			if !slices.Equal(tr.trace, wantTrace) || got.Calls != len(tr.trace) {
				t.Errorf("Calls=%d trace=%q, want exactly %q", got.Calls, tr.trace, wantTrace)
			}
			records, reason := []reader.Observation{prior}, "unavailable"
			if status == 200 {
				records, reason = append(records, sentinel), ""
			}
			if got.Complete != (status == 200) || got.Reason != reason || !slices.Equal(got.Records, records) {
				t.Errorf("got %+v, want Complete=%t Reason=%q Records=%+v", got, status == 200, reason, records)
			}
		})
	}
}

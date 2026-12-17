package wastehistorypagepartition_test

import (
	"context"
	"encoding/json"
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

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestPageBudgetIsPerAttempt(t *testing.T) {
	checkTraversal(t, 2, "budget")
}

func TestTerminalContinuationCompletesTraversal(t *testing.T) {
	// A terminal page at the limit still exhausts the reader's budget.
	checkTraversal(t, 4, "")
}

func checkTraversal(t *testing.T, pages int, wantReason string) {
	t.Helper()
	const repo = "fixture/one"
	const runs = "GET https://history.invalid/repos/" + repo + "/actions/runs"
	const first = runs + "/7/attempts/1/jobs?page="
	const second = runs + "/7/attempts/2/jobs?page="
	const runPage = `{"Repo":"fixture/one","Run":0,"Attempt":0,"Page":1,"Final":true,"Rows":[{"ID":7,"Attempts":2,"Workflow":"build","Created":"2026-01-01T00:00:00Z"}]}`

	bodies := map[string]string{runs + "?page=1": runPage}
	jobPage := func(attempt, page, id int, final bool) history.Observation {
		t.Helper()
		job := history.Job{ID: strconv.Itoa(id), Status: "completed", Start: "2026-01-02T00:00:00Z", End: "2026-01-02T00:01:00Z", Runner: "linux"}
		data, err := json.Marshal(job)
		if err != nil {
			t.Fatal(err)
		}
		key := fmt.Sprintf("%s/7/attempts/%d/jobs?page=%d", runs, attempt, page)
		bodies[key] = fmt.Sprintf(`{"Repo":"fixture/one","Run":7,"Attempt":%d,"Page":%d,"Final":%t,"Rows":[%s]}`, attempt, page, final, data)
		return history.Observation{Repo: repo, Workflow: "build", Key: history.Key{Run: 7, Attempt: attempt, Job: id}, Job: job}
	}
	one := jobPage(1, 1, 11, false)
	two := jobPage(1, 2, 12, false)
	three := jobPage(1, 3, 13, true)
	next := jobPage(2, 1, 21, true)

	wantRequests := []string{runs + "?page=1", first + "1", first + "2"}
	wantRows := []history.Observation{one, two}
	if wantReason == "" {
		wantRequests = append(wantRequests, first+"3")
		wantRows = append(wantRows, three)
	}
	wantRequests = append(wantRequests, second+"1")
	wantRows = append(wantRows, next)

	var requests []string
	rt := transport(func(req *http.Request) (*http.Response, error) {
		key := req.Method + " " + req.URL.String()
		requests = append(requests, key)
		body, ok := bodies[key]
		if !ok {
			return nil, fmt.Errorf("unexpected request %s", key)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	query := history.Query{Repo: repo, From: from, To: from.Add(30 * 24 * time.Hour)}
	budget := history.Budget{Requests: 10, Pages: pages, Elapsed: 3 * time.Second}
	got := history.ListJobAttempts(context.Background(), query, rt, true, budget)
	if !slices.Equal(requests, wantRequests) || got.Calls != len(wantRequests) {
		t.Errorf("requests = %q, Calls = %d, want %q and %d calls", requests, got.Calls, wantRequests, len(wantRequests))
	}
	if got.Complete != (wantReason == "") || got.Reason != wantReason {
		t.Errorf("Complete = %t, Reason = %q, want %t, %q", got.Complete, got.Reason, wantReason == "", wantReason)
	}
	if !slices.Equal(got.Records, wantRows) {
		t.Errorf("records = %+v, want %+v", got.Records, wantRows)
	}
}

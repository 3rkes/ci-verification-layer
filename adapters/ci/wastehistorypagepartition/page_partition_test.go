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
	checkTraversal(t, 2, "budget", 1, false)
}

func TestTerminalContinuationCompletesTraversal(t *testing.T) {
	// A terminal page at the limit still exhausts the reader's budget.
	checkTraversal(t, 4, "", 1, false)
}

func TestFinalPageAtAttemptCap(t *testing.T) {
	for _, tc := range []struct {
		name        string
		longAttempt int
		emptyFinal  bool
	}{
		{"populated_first", 1, false},
		{"empty_first", 1, true},
		{"populated_second", 2, false},
		{"empty_second", 2, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Run("at_cap", func(t *testing.T) {
				checkTraversal(t, 3, "budget", tc.longAttempt, tc.emptyFinal)
			})
			t.Run("below_cap", func(t *testing.T) {
				checkTraversal(t, 4, "", tc.longAttempt, tc.emptyFinal)
			})
		})
	}
}

func checkTraversal(t *testing.T, pages int, wantReason string, longAttempt int, emptyFinal bool) {
	t.Helper()
	const repo = "fixture/one"
	const runs = "GET https://history.invalid/repos/" + repo + "/actions/runs"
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
	wantRequests := []string{runs + "?page=1"}
	var wantRows []history.Observation
	for attempt := 1; attempt <= 2; attempt++ {
		prefix := fmt.Sprintf("%s/7/attempts/%d/jobs?page=", runs, attempt)
		wantRequests = append(wantRequests, prefix+"1")
		short := attempt != longAttempt
		wantRows = append(wantRows, jobPage(attempt, 1, attempt*10+1, short))
		if short {
			continue
		}
		wantRequests = append(wantRequests, prefix+"2")
		wantRows = append(wantRows, jobPage(attempt, 2, attempt*10+2, false))
		if emptyFinal {
			bodies[prefix+"3"] = fmt.Sprintf(`{"Repo":"fixture/one","Run":7,"Attempt":%d,"Page":3,"Final":true,"Rows":[]}`, attempt)
		} else {
			last := jobPage(attempt, 3, attempt*10+3, true)
			if pages >= 3 {
				wantRows = append(wantRows, last)
			}
		}
		if pages >= 3 {
			wantRequests = append(wantRequests, prefix+"3")
		}
	}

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

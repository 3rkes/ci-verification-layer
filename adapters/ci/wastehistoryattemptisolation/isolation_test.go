package wastehistoryattemptisolation_test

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

const repo = "fixture/one"
const runs = "https://history.invalid/repos/" + repo + "/actions/runs"

type pages map[string]string

func (p pages) RoundTrip(req *http.Request) (*http.Response, error) {
	body, ok := p[req.URL.String()]
	if !ok || req.Method != http.MethodGet {
		return nil, fmt.Errorf("unexpected request %s %s", req.Method, req.URL)
	}
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
}

func TestReaderConflictIsolationAcrossAttempts(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	query := history.Query{Repo: repo, From: from, To: from.Add(30 * 24 * time.Hour)}
	budget := history.Budget{Requests: 8, Pages: 3, Elapsed: 3 * time.Second}
	job := func(runner string) history.Job {
		return history.Job{ID: "7", Status: "completed", Start: "2026-01-02T00:00:00Z", End: "2026-01-02T00:01:00Z", Runner: runner}
	}
	want := []history.Observation{
		{Repo: repo, Workflow: "build", Key: history.Key{Run: 1, Attempt: 2, Job: 7}, Job: job("windows")},
		{Repo: repo, Workflow: "check", Key: history.Key{Run: 2, Attempt: 1, Job: 7}, Job: job("macos")},
	}
	for _, reverse := range []bool{false, true} {
		t.Run(fmt.Sprintf("reverse=%t", reverse), func(t *testing.T) {
			conflicts := []history.Job{job("linux"), job("windows")}
			runRows := []map[string]any{
				{"ID": 1, "Attempts": 2, "Workflow": "build", "Created": "2026-01-01T00:00:00Z"},
				{"ID": 2, "Attempts": 1, "Workflow": "check", "Created": "2026-01-01T00:00:00Z"},
			}
			if reverse {
				slices.Reverse(conflicts)
				slices.Reverse(runRows)
			}
			page := func(run, attempt int, rows any) string {
				t.Helper()
				data, err := json.Marshal(map[string]any{"Repo": repo, "Run": run, "Attempt": attempt, "Page": 1, "Final": true, "Rows": rows})
				if err != nil {
					t.Fatal(err)
				}
				return string(data)
			}
			transport := pages{
				runs + "?page=1":                   page(0, 0, runRows),
				runs + "/1/attempts/1/jobs?page=1": page(1, 1, conflicts),
				runs + "/1/attempts/2/jobs?page=1": page(1, 2, []history.Job{job("windows")}),
				runs + "/2/attempts/1/jobs?page=1": page(2, 1, []history.Job{job("macos")}),
			}
			got := history.ListJobAttempts(context.Background(), query, transport, true, budget)
			if got.Complete || got.Reason != "conflict" || !slices.Equal(got.Records, want) {
				t.Fatalf("got %+v, want incomplete conflict with only %+v", got, want)
			}
		})
	}
}

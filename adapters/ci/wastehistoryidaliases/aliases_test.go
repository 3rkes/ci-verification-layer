package wastehistoryidaliases_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

type pages map[string]string

func (p pages) RoundTrip(req *http.Request) (*http.Response, error) {
	body, ok := p[req.URL.String()]
	if !ok || req.Method != http.MethodGet {
		return nil, fmt.Errorf("unexpected request %s %s", req.Method, req.URL)
	}
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
}

func TestReaderIDAliasIsolation(t *testing.T) {
	const runs = "https://history.invalid/repos/fixture/one/actions/runs"
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	query := history.Query{Repo: "fixture/one", From: from, To: from.AddDate(0, 0, 30)}
	budget := history.Budget{Requests: 3, Pages: 2, Elapsed: time.Second}
	canonical := history.Job{ID: "1", Status: "completed", Start: "2026-11-02T00:00:00Z", End: "2026-11-02T00:01:00Z", Runner: "linux"}
	want := history.Observation{Repo: query.Repo, Workflow: "build", Key: history.Key{Run: 7, Attempt: 1, Job: 1}, Job: canonical}

	check := func(t *testing.T, reason string, count int, jobs ...history.Job) {
		t.Helper()
		rows, err := json.Marshal(jobs)
		if err != nil {
			t.Fatal(err)
		}
		transport := pages{
			runs + "?page=1":                   `{"Repo":"fixture/one","Run":0,"Attempt":0,"Page":1,"Final":true,"Rows":[{"ID":7,"Attempts":1,"Workflow":"build","Created":"2026-11-02T00:00:00Z"}]}`,
			runs + "/7/attempts/1/jobs?page=1": fmt.Sprintf(`{"Repo":"fixture/one","Run":7,"Attempt":1,"Page":1,"Final":true,"Rows":%s}`, rows),
		}
		got := history.ListJobAttempts(context.Background(), query, transport, true, budget)
		if got.Calls != 2 || got.Complete != (reason == "") || got.Reason != reason || len(got.Records) != count || (count == 1 && got.Records[0] != want) {
			t.Fatalf("jobs %s: got %+v, want reason %q and %d canonical records", rows, got, reason, count)
		}
	}

	check(t, "", 1, canonical)
	for name, id := range map[string]string{"leading_zero": "01", "plus": "+1", "trailing_space": "1 "} {
		t.Run(name, func(t *testing.T) {
			alias := canonical
			alias.ID = id
			alias.Runner = "windows"
			check(t, "malformed", 0, alias)
			check(t, "malformed", 1, canonical, alias)
			check(t, "malformed", 1, alias, canonical)
		})
	}
}

package wastehistoryendbounds_test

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

const repo = "fixture/one"

type pages map[string]string

func (p pages) RoundTrip(r *http.Request) (*http.Response, error) {
	body, ok := p[r.URL.String()]
	if !ok || r.Method != http.MethodGet {
		return nil, fmt.Errorf("unexpected request %s %s", r.Method, r.URL)
	}
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
}

func TestReaderMalformedEndAtWindowBoundary(t *testing.T) {
	const runs = "https://history.invalid/repos/" + repo + "/actions/runs"
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	query := history.Query{Repo: repo, From: from, To: from.AddDate(0, 0, 30)}
	budget := history.Budget{Requests: 4, Pages: 2, Elapsed: time.Second}

	// Isolate each reason because the reader retains only the first failure.
	for _, tc := range []struct {
		name, id string
		offset   time.Duration
		reason   string
		count    int
	}{
		{"outside", "41", -time.Nanosecond, "malformed", 0},
		{"inside", "42", time.Nanosecond, "invalid_interval", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			job := history.Job{ID: tc.id, Status: "completed", Start: from.Add(tc.offset).Format(time.RFC3339Nano), End: "bad-end", Runner: "linux"}
			row, err := json.Marshal(job)
			if err != nil {
				t.Fatal(err)
			}
			transport := pages{
				runs + "?page=1":                   `{"Repo":"fixture/one","Run":0,"Attempt":0,"Page":1,"Final":true,"Rows":[{"ID":7,"Attempts":1,"Workflow":"ci","Created":"2026-10-31T23:59:00Z"}]}`,
				runs + "/7/attempts/1/jobs?page=1": `{"Repo":"fixture/one","Run":7,"Attempt":1,"Page":1,"Final":true,"Rows":[` + string(row) + `]}`,
			}
			got := history.ListJobAttempts(context.Background(), query, transport, true, budget)
			if got.Calls != 2 || got.Complete || got.Reason != tc.reason || len(got.Records) != tc.count {
				t.Fatalf("want two calls, incomplete with %q and %d records, got %+v", tc.reason, tc.count, got)
			}
			if tc.count == 1 {
				job.End = ""
				want := history.Observation{Repo: repo, Workflow: "ci", Key: history.Key{Run: 7, Attempt: 1, Job: 42}, Job: job, DurationReason: "invalid_interval"}
				if got.Records[0] != want {
					t.Errorf("got %+v, want %+v", got.Records[0], want)
				}
			}
		})
	}
}

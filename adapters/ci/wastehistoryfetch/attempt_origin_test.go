package wastehistoryfetch_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

type originPages map[string]string

func (p originPages) RoundTrip(req *http.Request) (*http.Response, error) {
	body, ok := p[req.URL.RequestURI()]
	if !ok || req.Method != http.MethodGet || req.URL.Host != "history.invalid" {
		return nil, fmt.Errorf("unexpected fixture request %s %s", req.Method, req.URL)
	}
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
}

func TestAttemptPageOriginSurvivesJobJoin(t *testing.T) {
	const runs = "/repos/fixture/one/actions/runs"
	const first = `{"ID":"73","Status":"completed","Start":"2025-11-04T00:00:00Z","End":"2025-11-04T00:00:01Z","Runner":"linux"}`
	const retry = `{"ID":"73","Status":"completed","Start":"2025-11-05T00:00:00Z","End":"2025-11-05T00:00:02Z","Runner":"macos"}`
	page := func(attempt int, rows string) string {
		return fmt.Sprintf(`{"Repo":"fixture/one","Run":41,"Attempt":%d,"Page":1,"Final":true,"Rows":[%s]}`, attempt, rows)
	}
	from := time.Date(2025, 11, 1, 0, 0, 0, 0, time.UTC)
	query := history.Query{Repo: "fixture/one", From: from, To: from.AddDate(0, 0, 30)}
	budget := history.Budget{Requests: 10, Pages: 3, Elapsed: time.Second}
	for _, tc := range []struct {
		name       string
		listing    string
		retryScope int
	}{
		{"original_first", first + "," + retry, 2},
		{"retry_first", retry + "," + first, 2},
		{"wrong_attempt_envelope", first + "," + retry, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pages := originPages{
				runs + "?page=1":                    `{"Repo":"fixture/one","Run":0,"Attempt":0,"Page":1,"Final":true,"Rows":[{"ID":41,"Attempts":2,"Workflow":"build","Created":"2025-11-04T00:00:00Z"}]}`,
				runs + "/41/attempts/1/jobs?page=1": page(1, first),
				runs + "/41/attempts/2/jobs?page=1": page(tc.retryScope, retry),
				runs + "/41/jobs?page=1":            page(0, tc.listing),
			}
			got := history.ListJobAttempts(context.Background(), query, pages, true, budget)
			wantComplete := tc.retryScope == 2
			wantReason := ""
			want := map[history.Key]string{{Run: 41, Attempt: 1, Job: 73}: "linux"}
			if wantComplete {
				want[history.Key{Run: 41, Attempt: 2, Job: 73}] = "macos"
			} else {
				wantReason = "malformed"
			}
			if got.Complete != wantComplete || got.Reason != wantReason || got.Calls != 3 || len(got.Records) != len(want) {
				t.Fatalf("unexpected traversal: %+v", got)
			}
			for _, row := range got.Records {
				runner, ok := want[row.Key]
				if !ok || row.Job.ID != "73" || row.Job.Runner != runner {
					t.Fatalf("unexpected job join: %+v, remaining keys: %v", row, want)
				}
				delete(want, row.Key)
			}
		})
	}
}

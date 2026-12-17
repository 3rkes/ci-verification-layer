package wastehistorystatusmatrix_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

type pages struct {
	bodies map[string]string
	calls  []string
}

func (p *pages) RoundTrip(r *http.Request) (*http.Response, error) {
	p.calls = append(p.calls, r.Method+" "+r.URL.String())
	body, ok := p.bodies[r.URL.String()]
	if !ok || r.Method != http.MethodGet {
		return nil, fmt.Errorf("unexpected request %s %s", r.Method, r.URL)
	}
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
}

const start = "2026-11-02T12:00:00Z"

func checkJobs(t *testing.T, jobs []history.Job, reason string, keep ...int) {
	t.Helper()
	checkRows(t, jobs, reason, 0, keep...)
}

// invalidID identifies the one retained job whose end must be cleared, or zero for none.
func checkRows(t *testing.T, jobs []history.Job, reason string, invalidID int, keep ...int) {
	t.Helper()
	rows, err := json.Marshal(jobs)
	if err != nil {
		t.Fatal(err)
	}
	const runs = "https://history.invalid/repos/fixture/one/actions/runs"
	transport := &pages{bodies: map[string]string{
		runs + "?page=1":                   `{"Repo":"fixture/one","Run":0,"Attempt":0,"Page":1,"Final":true,"Rows":[{"ID":7,"Attempts":1,"Workflow":"ci","Created":"2026-11-02T11:59:00Z"}]}`,
		runs + "/7/attempts/1/jobs?page=1": `{"Repo":"fixture/one","Run":7,"Attempt":1,"Page":1,"Final":true,"Rows":` + string(rows) + `}`,
	}}
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	query := history.Query{Repo: "fixture/one", From: from, To: from.AddDate(0, 0, 30)}
	budget := history.Budget{Requests: 4, Pages: 2, Elapsed: time.Second}
	got := history.ListJobAttempts(context.Background(), query, transport, true, budget)
	if len(transport.calls) != 2 || transport.calls[0] != "GET "+runs+"?page=1" || transport.calls[1] != "GET "+runs+"/7/attempts/1/jobs?page=1" {
		t.Fatalf("unexpected calls: %v", transport.calls)
	}
	if got.Calls != 2 || got.Complete != (reason == "") || got.Reason != reason || len(got.Records) != len(keep) {
		t.Fatalf("want two calls, reason %q and jobs %v, got %+v", reason, keep, got)
	}
	for i, id := range keep {
		want := history.Observation{Repo: query.Repo, Workflow: "ci", Key: history.Key{Run: 7, Attempt: 1, Job: id}, Job: jobs[id-1]}
		if id == invalidID {
			want.Job.End = ""
			want.DurationReason = history.InvalidInterval
		}
		if got.Records[i] != want {
			t.Errorf("job %d: got %+v, want %+v", id, got.Records[i], want)
		}
	}
}

func TestReaderMissingEndsPreserveStatusAndMeasuredSiblings(t *testing.T) {
	var jobs []history.Job
	for i, status := range []string{"running", "pending", "unknown", "completed", "completed", "completed", "not_run"} {
		jobs = append(jobs, history.Job{ID: strconv.Itoa(i + 1), Status: status, Start: start, Runner: "linux"})
	}
	// Empty ends must stay distinct from a measured zero and a positive interval.
	jobs[4].End = start
	jobs[5].End = "2026-11-02T12:01:00Z"
	jobs[6].Start = ""
	checkJobs(t, jobs, "", 1, 2, 3, 4, 5, 6)
}

func TestReaderUnsupportedStatusRetainsValidSiblings(t *testing.T) {
	checkJobs(t, []history.Job{
		{ID: "1", Status: "running", Start: start, Runner: "linux"},
		{ID: "2", Status: "unsupported", Start: start, Runner: "linux"},
		{ID: "3", Status: "completed", Start: start, End: start, Runner: "linux"},
	}, "malformed", 1, 3)
}

func TestReaderInvalidEndsPreserveStatusAndMeasuredSiblings(t *testing.T) {
	for _, status := range []string{"completed", "running", "pending", "unknown"} {
		for _, tc := range []struct{ name, end string }{
			{"malformed", "invalid-time"},
			{"unsupported_offset", "2026-11-02T13:01:00+01:00"},
			{"reversed", "2026-11-02T11:59:59Z"},
		} {
			t.Run(status+"/"+tc.name, func(t *testing.T) {
				jobs := []history.Job{
					{ID: "1", Status: "completed", Start: start, End: start, Runner: "linux"},
					{ID: "2", Status: status, Start: "2026-11-02T12:00:01Z", End: tc.end, Runner: "windows"},
					{ID: "3", Status: "completed", Start: start, End: "2026-11-02T12:01:00Z", Runner: "macos"},
					{ID: "4", Status: "completed", Start: start, Runner: "linux"},
				}
				checkRows(t, jobs, "invalid_interval", 2, 1, 2, 3, 4)
				t.Run("corrected_equal_end", func(t *testing.T) {
					jobs[1].End = jobs[1].Start
					checkJobs(t, jobs, "", 1, 2, 3, 4)
				})
			})
		}
	}
}

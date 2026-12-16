package wastehistorybudgetadmission_test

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

const (
	runs = "GET https://history.invalid/repos/fixture/one/actions/runs?page=1"
	jobs = "GET https://history.invalid/repos/fixture/one/actions/runs/7/attempts/1/jobs?page=1"
)

type history struct{ trace []string }

func (h *history) RoundTrip(req *http.Request) (*http.Response, error) {
	call := req.Method + " " + req.URL.String()
	h.trace = append(h.trace, call)
	if err := req.Context().Err(); err != nil {
		return nil, err
	}
	var body string
	switch call {
	case runs:
		body = `{"Repo":"fixture/one","Run":0,"Attempt":0,"Page":1,"Final":true,
 "Rows":[{"ID":7,"Attempts":1,"Workflow":"ci","Created":"2026-01-02T00:00:00Z"}]}`
	case jobs:
		body = `{"Repo":"fixture/one","Run":7,"Attempt":1,"Page":1,"Final":true,
 "Rows":[{"ID":"9","Status":"completed","Start":"2026-01-02T00:01:00Z","End":"2026-01-02T00:02:00Z","Runner":"linux"}]}`
	default:
		return nil, fmt.Errorf("unexpected request %q", call)
	}
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
}

func TestReaderBudgetAdmission(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	q := reader.Query{Repo: "fixture/one", From: from, To: from.Add(30 * 24 * time.Hour)}
	maxBudget := reader.Budget{Requests: 1000, Pages: 1000, Elapsed: 15 * time.Minute}
	read := func(b reader.Budget, want ...string) reader.Result {
		t.Helper()
		h := new(history)
		got := reader.ListJobAttempts(context.Background(), q, h, true, b)
		if got.Calls != len(h.trace) || !slices.Equal(h.trace, want) {
			t.Errorf("budget %+v: Calls=%d trace=%q, want %q", b, got.Calls, h.trace, want)
		}
		return got
	}
	reject := func(b reader.Budget) {
		t.Helper()
		got := read(b)
		if got.Reason != "invalid_budget" || got.Complete || len(got.Records) != 0 {
			t.Errorf("budget %+v: want incomplete invalid_budget with no records, got %+v", b, got)
		}
	}
	for _, n := range []int{0, -1, 1001} {
		b := maxBudget
		b.Requests = n
		reject(b)
		b = maxBudget
		b.Pages = n
		reject(b)
	}
	for _, d := range []time.Duration{0, -time.Nanosecond, 15*time.Minute + time.Nanosecond} {
		b := maxBudget
		b.Elapsed = d
		reject(b)
	}
	got := read(maxBudget, runs, jobs)
	want := reader.Observation{Repo: q.Repo, Workflow: "ci", Key: reader.Key{Run: 7, Attempt: 1, Job: 9},
		Job: reader.Job{ID: "9", Status: "completed", Start: "2026-01-02T00:01:00Z", End: "2026-01-02T00:02:00Z", Runner: "linux"},
	}
	if !got.Complete || got.Reason != "" || len(got.Records) != 1 || got.Records[0] != want {
		t.Errorf("maximum budget: want complete history with %+v, got %+v", want, got)
	}
}

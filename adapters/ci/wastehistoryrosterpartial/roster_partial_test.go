package wastehistoryrosterpartial_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

type trackedBody struct {
	io.Reader
	closes int
}

func (b *trackedBody) Close() error {
	b.closes++
	return nil
}

func TestListJobAttemptsRootPageTwo(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	query := history.Query{Repo: "fixture/one", From: from, To: from.AddDate(0, 0, 30)}
	budget := history.Budget{Requests: 20, Pages: 10, Elapsed: time.Minute}

	const root = "GET https://history.invalid/repos/fixture/one/actions/runs"
	const first = `{"Repo":"fixture/one","Run":0,"Attempt":0,"Page":1,"Final":false,"Rows":[
 {"ID":1,"Attempts":1,"Workflow":"build","Created":"2026-01-02T00:00:00Z"},
 {"ID":2,"Attempts":1,"Workflow":"lint","Created":"2026-01-02T00:00:00Z"}]}`
	const second = `{"Repo":"fixture/one","Run":0,"Attempt":0,"Page":2,"Final":true,"Rows":[
 {"ID":3,"Attempts":1,"Workflow":"deploy","Created":"2026-01-02T00:00:00Z"}]}`

	paddedSecond := func(size int) string {
		return second + strings.Repeat(" ", size-len(second))
	}

	jobs := map[string]string{}
	var records []history.Observation
	for i, workflow := range []string{"build", "lint", "deploy"} {
		run := i + 1
		job := history.Job{ID: fmt.Sprint(10 + run), Status: "completed", Runner: "linux", Start: "2026-01-02T00:01:00Z", End: "2026-01-02T00:02:00Z"}
		records = append(records, history.Observation{
			Repo: query.Repo, Workflow: workflow, Key: history.Key{Run: run, Attempt: 1, Job: 10 + run}, Job: job,
		})
		rows, err := json.Marshal([]history.Job{job})
		if err != nil {
			t.Fatal(err)
		}
		path := fmt.Sprintf("%s/%d/attempts/1/jobs?page=1", root, run)
		jobs[path] = fmt.Sprintf(`{"Repo":"fixture/one","Run":%d,"Attempt":1,"Page":1,"Final":true,"Rows":%s}`, run, rows)
	}

	for _, tc := range []struct {
		name   string
		status int
		body   string
		err    error
		reason string
	}{
		{"transport_error", 0, "", errors.New("synthetic transport failure"), "missing_page"},
		{"http_503", http.StatusServiceUnavailable, second, nil, "unavailable"},
		{"truncated_json", http.StatusOK, strings.TrimSuffix(second, "}"), nil, "malformed"},
		{"terminal_success", http.StatusOK, second, nil, ""},
		{"terminal_65535_bytes", http.StatusOK, paddedSecond(65535), nil, ""},
		{"terminal_65536_bytes", http.StatusOK, paddedSecond(65536), nil, ""},
		{"terminal_65537_bytes", http.StatusOK, paddedSecond(65537), nil, "unavailable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls []string
			fake := transport(func(req *http.Request) (*http.Response, error) {
				call := req.Method + " " + req.URL.String()
				calls = append(calls, call)
				status, body := http.StatusOK, jobs[call]
				switch call {
				case root + "?page=1":
					body = first
				case root + "?page=2":
					if tc.err != nil {
						return nil, tc.err
					}
					status, body = tc.status, tc.body
				default:
					if body == "" {
						return nil, fmt.Errorf("unexpected request %s", call)
					}
				}
				responseBody := &trackedBody{Reader: strings.NewReader(body)}
				t.Cleanup(func() {
					if responseBody.closes != 1 {
						t.Errorf("%s: body closed %d times, want 1", call, responseBody.closes)
					}
				})
				return &http.Response{StatusCode: status, Body: responseBody}, nil
			})
			got := history.ListJobAttempts(context.Background(), query, fake, true, budget)
			wantCalls := []string{root + "?page=1", root + "?page=2", root + "/1/attempts/1/jobs?page=1", root + "/2/attempts/1/jobs?page=1"}
			wantRecords := records[:2]
			complete := tc.reason == ""
			if complete {
				wantCalls = append(wantCalls, root+"/3/attempts/1/jobs?page=1")
				wantRecords = records
			}
			if !slices.Equal(calls, wantCalls) || got.Calls != len(wantCalls) {
				t.Errorf("requests = %q (reported %d), want %q", calls, got.Calls, wantCalls)
			}
			if got.Complete != complete || got.Reason != tc.reason {
				t.Errorf("complete=%t reason=%q, want complete=%t reason=%q", got.Complete, got.Reason, complete, tc.reason)
			}
			if !slices.Equal(got.Records, wantRecords) {
				t.Errorf("records = %+v, want %+v", got.Records, wantRecords)
			}
		})
	}
}

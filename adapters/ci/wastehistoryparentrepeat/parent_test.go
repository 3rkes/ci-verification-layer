package wastehistoryparentrepeat_test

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

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestReaderRepeatedParentCost(t *testing.T) {
	from := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	query := reader.Query{Repo: "fixture/one", From: from, To: from.AddDate(0, 0, 30)}
	// The reader marks results partial on reaching either limit.
	budget := reader.Budget{Requests: 6, Pages: 3, Elapsed: 3 * time.Second}
	const root = "GET https://history.invalid/repos/fixture/one/actions/runs"
	want := []string{
		root + "?page=1", root + "?page=2",
		root + "/10/attempts/1/jobs?page=1",
		root + "/10/attempts/2/jobs?page=1",
		root + "/20/attempts/1/jobs?page=1",
	}
	const parent = `{"ID":10,"Attempts":2,"Workflow":"build","Created":"2026-11-02T00:00:00Z"}`
	const other = `{"ID":20,"Attempts":1,"Workflow":"lint","Created":"2026-11-03T00:00:00Z"}`
	const runs = `{"Repo":"fixture/one","Run":0,"Attempt":0,"Page":%d,"Final":%t,"Rows":[%s]}`
	const jobs = `{"Repo":"fixture/one","Run":%d,"Attempt":%d,"Page":1,"Final":true,"Rows":[
{"ID":"%d","Status":"completed","Start":"2026-11-04T01:00:00Z","End":"2026-11-04T01:02:00Z","Runner":"linux"}]}`

	read := func(label, second string) []reader.Observation {
		t.Helper()
		pages := map[string]string{
			want[0]: fmt.Sprintf(runs, 1, false, parent),
			want[1]: fmt.Sprintf(runs, 2, true, second),
			want[2]: fmt.Sprintf(jobs, 10, 1, 101),
			want[3]: fmt.Sprintf(jobs, 10, 2, 102),
			want[4]: fmt.Sprintf(jobs, 20, 1, 201),
		}
		var trace []string
		rt := transport(func(r *http.Request) (*http.Response, error) {
			key := r.Method + " " + r.URL.String()
			trace = append(trace, key)
			if err := r.Context().Err(); err != nil {
				return nil, err
			}
			body, ok := pages[key]
			if !ok {
				return nil, fmt.Errorf("unexpected request %s", key)
			}
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
		})
		got := reader.ListJobAttempts(context.Background(), query, rt, true, budget)
		if !slices.Equal(trace, want) || got.Calls != len(trace) || !got.Complete || got.Reason != "" {
			t.Fatalf("%s: calls=%d complete=%t reason=%q trace=%q, want complete with %q", label, got.Calls, got.Complete, got.Reason, trace, want)
		}
		var keys []reader.Key
		for _, record := range got.Records {
			keys = append(keys, record.Key)
		}
		expected := []reader.Key{{Run: 10, Attempt: 1, Job: 101}, {Run: 10, Attempt: 2, Job: 102}, {Run: 20, Attempt: 1, Job: 201}}
		if !slices.Equal(keys, expected) {
			t.Fatalf("%s: keys=%v want %v", label, keys, expected)
		}
		t.Logf("%s: %d calls, complete, keys=%v", label, got.Calls, keys)
		return got.Records
	}
	control := read("control", other)
	repeated := read("repeated", parent+","+other)
	if !slices.Equal(control, repeated) {
		t.Fatalf("control=%+v repeated=%+v", control, repeated)
	}
}

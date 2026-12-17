package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"testing"

	history "github.com/3rkes/ci-verification-layer/adapters/ci/wastehistoryfetch"
)

type thirdAttemptTransport struct {
	first, third      int
	requests          []string
	calls, deliveries int
}

func (f *thirdAttemptTransport) counts() (int, int) { return f.calls, f.deliveries }

func (f *thirdAttemptTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	f.requests = append(f.requests, r.Method+" "+r.URL.String())
	p := page{Repo: "fixture/one", Page: 1, Final: true}
	const begin = "2026-11-01T00:00:00Z"
	timed := func(id string, seconds int) history.Job {
		return job(id, begin, fmt.Sprintf("2026-11-01T00:00:%02dZ", seconds))
	}
	switch r.URL.RequestURI() {
	case root + "?page=1":
		p.Rows = []map[string]any{{"ID": 1, "Attempts": 3, "Workflow": "wf", "Created": begin}}
	case root + "/1/attempts/1/jobs?page=1":
		p.Run, p.Attempt, p.Rows = 1, 1, []history.Job{timed("1", f.first), job("4", begin, "2026-10-31T23:59:59Z")}
	case root + "/1/attempts/2/jobs?page=1":
		p.Run, p.Attempt, p.Rows = 1, 2, []history.Job{timed("2", 7)}
	case root + "/1/attempts/3/jobs?page=1":
		p.Run, p.Attempt, p.Rows = 1, 3, []history.Job{timed("3", f.third)}
	default:
		return nil, fmt.Errorf("unexpected request %v", r.URL)
	}
	data, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}
	f.calls++
	if rows, ok := p.Rows.([]history.Job); ok {
		f.deliveries += len(rows)
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(data))}, nil
}

func TestThirdAttemptSubtotal(t *testing.T) {
	const runs = "GET https://history.invalid/repos/fixture/one/actions/runs"
	wantRequests := []string{runs + "?page=1", runs + "/1/attempts/1/jobs?page=1", runs + "/1/attempts/2/jobs?page=1", runs + "/1/attempts/3/jobs?page=1"}
	for _, tc := range []struct {
		name         string
		first, third int
		retry        float64
	}{
		{"original", 11, 5, 12}, {"swapped", 5, 11, 18},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &thirdAttemptTransport{first: tc.first, third: tc.third}
			var out bytes.Buffer
			err := runCapture(context.Background(), &out, f)
			if !reflect.DeepEqual(f.requests, wantRequests) {
				t.Errorf("requests %v, want %v", f.requests, wantRequests)
			}
			if err != nil {
				t.Fatalf("runCapture: %v, requests %v", err, f.requests)
			}
			var got struct {
				capture
				FullSeconds, ActualBill json.RawMessage
			}
			if err := json.Unmarshal(out.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			n := len(f.requests)
			if got.ReaderCalls != n || got.FakeCalls != n || f.calls != n || f.deliveries != 4 || got.Deliveries != 4 {
				t.Errorf("recorded %d calls, served %d calls and %d jobs: %s", n, f.calls, f.deliveries, out.String())
			}
			if got.Complete || got.Reason != "invalid_interval" || string(got.FullSeconds) != "null" || string(got.ActualBill) != "null" || got.Timed != 3 || got.ObservedSeconds != 23 || got.RetrySeconds != tc.retry {
				t.Errorf("want incomplete invalid_interval, 3 timed jobs, 23 observed and %g retry seconds: %s", tc.retry, out.String())
			}
			want := map[history.Key]int{
				{Run: 1, Attempt: 1, Job: 1}: tc.first,
				{Run: 1, Attempt: 1, Job: 4}: 0,
				{Run: 1, Attempt: 2, Job: 2}: 7,
				{Run: 1, Attempt: 3, Job: 3}: tc.third,
			}
			for _, row := range got.Executions {
				seconds, ok := want[row.Key]
				if !ok || row.Repo != "fixture/one" || row.Workflow != "wf" {
					t.Fatalf("unexpected or duplicate execution %+v", row)
				}
				delete(want, row.Key)
				if seconds == 0 {
					if row.Seconds != nil || row.DurationReason != "invalid_interval" {
						t.Errorf("expected reversed interval: %+v", row)
					}
				} else if row.Seconds == nil || *row.Seconds != float64(seconds) {
					t.Errorf("want %d seconds for %+v: %s", seconds, row.Key, out.String())
				}
			}
			if len(want) != 0 {
				t.Errorf("missing executions %v", want)
			}
		})
	}
}

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"testing"
)

type parallelElapsedReplay struct {
	replay
	begin, end string
	trace      []string
}

func (f *parallelElapsedReplay) RoundTrip(req *http.Request) (*http.Response, error) {
	f.trace = append(f.trace, req.Method+" "+req.URL.String())
	resp, err := f.replay.RoundTrip(req)
	if err != nil || req.URL.RequestURI() != root+"/1/attempts/1/jobs?page=2" {
		return resp, err
	}
	defer resp.Body.Close()
	var p page
	var rows []struct{ ID, Status, Start, End, Runner string }
	p.Rows = &rows
	if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
		return nil, err
	}
	if len(rows) != 3 || rows[1].ID != "2" || rows[1].End != "" {
		return nil, fmt.Errorf("unexpected missing-end fixture: %+v", rows)
	}
	rows[1].Start, rows[1].End = f.begin, f.end
	data, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}
	resp.Body = io.NopCloser(bytes.NewReader(data))
	return resp, nil
}

func TestCaptureParallelElapsed(t *testing.T) {
	const runs = "GET https://history.invalid/repos/fixture/one/actions/runs"
	wantTrace := []string{runs + "?page=1", runs + "/1/attempts/1/jobs?page=1", runs + "/1/attempts/1/jobs?page=2", runs + "/1/attempts/2/jobs?page=1"}
	for _, tc := range []struct{ name, begin, end string }{
		{"overlap", "2026-11-01T00:00:10Z", "2026-11-01T00:00:40Z"},
		{"separate", "2026-11-01T00:02:00Z", "2026-11-01T00:02:30Z"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &parallelElapsedReplay{begin: tc.begin, end: tc.end}
			var out bytes.Buffer
			if err := runCapture(context.Background(), &out, f); err != nil {
				t.Fatalf("capture: %v, trace %v", err, f.trace)
			}
			var got struct {
				capture
				ActualBill, FullSeconds json.RawMessage
			}
			if err := json.Unmarshal(out.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			calls, deliveries := f.counts()
			if !slices.Equal(f.trace, wantTrace) || calls != len(f.trace) || got.ReaderCalls != calls || got.FakeCalls != calls || deliveries != 5 || got.Deliveries != deliveries {
				t.Errorf("trace %v, replay calls %d deliveries %d, output %s", f.trace, calls, deliveries, &out)
			}
			if got.Complete || got.Reason != "invalid_interval" || got.Timed != 3 || got.ObservedSeconds != 93 || got.RetrySeconds != 2 || string(got.ActualBill) != "null" || string(got.FullSeconds) != "null" {
				t.Errorf("unexpected capture: %s", &out)
			}
			want := []struct {
				attempt, id int
				begin       string
				seconds     float64
				reason      string
			}{
				{1, 1, start, 61, ""},
				{1, 2, tc.begin, 30, ""},
				{1, 3, start, 0, "invalid_interval"},
				{2, 1, "2026-11-30T23:59:59Z", 2, ""},
			}
			if len(got.Executions) != len(want) {
				t.Fatalf("want four distinct executions: %s", &out)
			}
			for i, w := range want {
				e := got.Executions[i]
				if e.Run != 1 || e.Attempt != w.attempt || e.Job != w.id || e.Start != w.begin || string(e.DurationReason) != w.reason {
					t.Errorf("execution %d: got %+v, want %+v", i, e, w)
				}
				if w.reason != "" {
					if e.Seconds != nil {
						t.Errorf("reversed job measured %v seconds", *e.Seconds)
					}
				} else if e.Seconds == nil || *e.Seconds != w.seconds {
					t.Errorf("execution %d: want %v seconds, output %s", i, w.seconds, &out)
				}
			}
		})
	}
}
